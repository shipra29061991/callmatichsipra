package routes

import (
	"cm-api/bitbucket"
	"cm-api/dto"
	"cm-api/github"
	"cm-api/gitlab"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type repoInspectResponse struct {
	ContainerType string                    `json:"containerType"`
	BuildCmd      string                    `json:"buildCmd"`
	RunCmd        string                    `json:"runCmd"`
	ServicePort   int                       `json:"servicePort"`
	DockerFile    string                    `json:"dockerFile"`
	Branch        string                    `json:"branch"`
	Files         []string                  `json:"files"`
	Envs          []dto.CreateEnvVarRequest `json:"envs"`
}

func (h *ProviderHandler) InspectRepository(c *gin.Context) {
	userID := c.GetUint("userId")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider id"})
		return
	}

	repo := strings.TrimSpace(c.Query("repo"))
	if repo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "repo is required"})
		return
	}

	branch := strings.TrimSpace(c.Query("branch"))
	if branch == "" {
		branch = "main"
	}

	provider, err := h.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}

	if provider.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	var files []string
	switch strings.ToLower(provider.Name) {
	case "github":
		token, err := github.GetInstallationTokenByProviderID(c.Request.Context(), h.db, uint(id))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		owner, repoName, err := parseGitHubRepo(repo)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		files, err = listGitHubFilesRecursive(c.Request.Context(), token.AccessToken, owner, repoName, branch, "")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		resp, err := inspectRepositoryFiles(files, func(path string) ([]byte, error) {
			return github.DownloadFile(c.Request.Context(), h.db, uint(id), owner, repoName, branch, path)
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		resp.Branch = branch
		resp.Files = files
		c.JSON(http.StatusOK, resp)
		return
	case "gitlab":
		files, err = listGitLabFilesRecursive(c.Request.Context(), h.db, userID, repo, branch, "")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		resp, err := inspectRepositoryFiles(files, func(path string) ([]byte, error) {
			return gitlab.DownloadFile(c.Request.Context(), h.db, userID, repo, branch, path)
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		resp.Branch = branch
		resp.Files = files
		c.JSON(http.StatusOK, resp)
		return
	case "bitbucket":
		files, err = listBitbucketFilesRecursive(c.Request.Context(), h.db, userID, repo, branch, "")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		resp, err := inspectRepositoryFiles(files, func(path string) ([]byte, error) {
			return bitbucket.DownloadFile(c.Request.Context(), h.db, userID, repo, branch, path)
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		resp.Branch = branch
		resp.Files = files
		c.JSON(http.StatusOK, resp)
		return
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "repository inspection is supported only for GitHub, GitLab, and Bitbucket providers"})
		return
	}
}

func listGitHubFilesRecursive(ctx context.Context, accessToken, owner, repo, branch, folderPath string) ([]string, error) {
	items, err := github.ListFilesFromRoot(ctx, accessToken, owner, repo, branch, folderPath)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, item := range items {
		switch item.Type {
		case "dir":
			nested, err := listGitHubFilesRecursive(ctx, accessToken, owner, repo, branch, item.Path)
			if err != nil {
				return nil, err
			}
			files = append(files, nested...)
		default:
			files = append(files, item.Path)
		}
	}

	return files, nil
}

func listGitLabFilesRecursive(ctx context.Context, db *gorm.DB, userID uint, repo, branch, folderPath string) ([]string, error) {
	items, err := gitlab.ListFilesFromRoot(ctx, db, userID, repo, branch, folderPath)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, item := range items {
		switch item.Type {
		case "tree":
			nested, err := listGitLabFilesRecursive(ctx, db, userID, repo, branch, item.Path)
			if err != nil {
				return nil, err
			}
			files = append(files, nested...)
		default:
			files = append(files, item.Path)
		}
	}

	return files, nil
}

func listBitbucketFilesRecursive(ctx context.Context, db *gorm.DB, userID uint, repo, branch, folderPath string) ([]string, error) {
	items, err := bitbucket.ListFilesFromRoot(ctx, db, userID, repo, branch, folderPath)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, item := range items {
		switch item.Type {
		case "commit_directory":
			nested, err := listBitbucketFilesRecursive(ctx, db, userID, repo, branch, item.Path)
			if err != nil {
				return nil, err
			}
			files = append(files, nested...)
		default:
			files = append(files, item.Path)
		}
	}

	return files, nil
}

func inspectRepositoryFiles(files []string, downloader func(path string) ([]byte, error)) (*repoInspectResponse, error) {
	resp := &repoInspectResponse{
		ServicePort: 3000,
		DockerFile:  "",
	}

	for _, envPath := range []string{findPathByBase(files, ".env"), findPathByBase(files, ".env.prod"), findPathByBase(files, ".env.production")} {
		if envPath == "" {
			continue
		}

		data, err := downloader(envPath)
		if err != nil {
			continue
		}

		resp.Envs = append(resp.Envs, parseEnvFileContent(string(data))...)
	}

	dockerfilePath := findPathByBase(files, "Dockerfile")
	if dockerfilePath == "" {
		dockerfilePath = findPathWithSuffix(files, ".dockerfile")
	}
	if dockerfilePath != "" {
		resp.ContainerType = "docker"
		resp.DockerFile = dockerfilePath
		resp.BuildCmd = fmt.Sprintf("docker build -f %s .", shellQuote(dockerfilePath))

		data, err := downloader(dockerfilePath)
		if err == nil {
			if port := detectExposePort(string(data)); port > 0 {
				resp.ServicePort = port
			}
			if cmd := detectDockerRunCommand(string(data)); cmd != "" {
				resp.RunCmd = cmd
			}
		}
		if resp.RunCmd == "" {
			resp.RunCmd = fmt.Sprintf("docker run -p %d:%d <image>", resp.ServicePort, resp.ServicePort)
		}
		return resp, nil
	}

	packageJSONPath := findPathByBase(files, "package.json")
	if packageJSONPath != "" {
		resp.ContainerType = "javascript"
		resp.ServicePort = 3000

		data, err := downloader(packageJSONPath)
		if err == nil {
			var pkg struct {
				Scripts         map[string]string `json:"scripts"`
				Main            string            `json:"main"`
				Dependencies    map[string]string `json:"dependencies"`
				DevDependencies map[string]string `json:"devDependencies"`
			}
			if json.Unmarshal(data, &pkg) == nil {
				resp.ServicePort = detectNodePort(pkg.Scripts)

				if pkg.Scripts["build"] != "" {
					resp.BuildCmd = npmCommand(packageJSONPath, "run build", true)
				} else {
					resp.BuildCmd = npmCommand(packageJSONPath, "install", false)
				}

				switch {
				case pkg.Scripts["start"] != "":
					resp.RunCmd = npmCommand(packageJSONPath, "run start", false)
				case pkg.Scripts["dev"] != "":
					resp.RunCmd = npmCommand(packageJSONPath, "run dev", false)
				case pkg.Scripts["serve"] != "":
					resp.RunCmd = npmCommand(packageJSONPath, "run serve", false)
				case isNodeFramework(pkg.Dependencies, pkg.DevDependencies, "next") && pkg.Scripts["dev"] != "":
					resp.RunCmd = npmCommand(packageJSONPath, "run dev", false)
				case pkg.Main != "":
					resp.RunCmd = fmt.Sprintf("node %s", shellQuote(path.Join(path.Dir(packageJSONPath), pkg.Main)))
				default:
					resp.RunCmd = npmCommand(packageJSONPath, "start", false)
				}
			}
		}

		if resp.RunCmd == "" {
			resp.RunCmd = npmCommand(packageJSONPath, "start", false)
		}
		if resp.BuildCmd == "" {
			resp.BuildCmd = npmCommand(packageJSONPath, "install", false)
		}
		return resp, nil
	}

	goModPath := findPathByBase(files, "go.mod")
	if goModPath != "" {
		resp.ContainerType = "go"
		moduleDir := path.Dir(goModPath)
		resp.BuildCmd = inDir(moduleDir, "go mod download")
		resp.ServicePort = 8080

		mainFile := findGoMainFile(files, moduleDir)
		if mainFile != "" {
			resp.RunCmd = inDir(path.Dir(mainFile), "go run .")
		} else {
			resp.RunCmd = inDir(moduleDir, "go run .")
		}

		if mainFile != "" {
			data, err := downloader(mainFile)
			if err == nil {
				if port := detectLiteralPort(string(data)); port > 0 {
					resp.ServicePort = port
				}
			}
		}
		return resp, nil
	}

	requirementsPath := findPathByBase(files, "requirements.txt")
	pyprojectPath := findPathByBase(files, "pyproject.toml")
	managePath := findPathByBase(files, "manage.py")
	mainPyPath := findPathByBase(files, "main.py")
	appPyPath := findPathByBase(files, "app.py")
	if requirementsPath != "" || pyprojectPath != "" || managePath != "" || appPyPath != "" || mainPyPath != "" {
		resp.ContainerType = "python"
		resp.ServicePort = 8000
		entryPath := firstNonEmpty(mainPyPath, appPyPath)
		if entryPath == "" {
			entryPath = managePath
		}

		requirementsContent := ""
		if requirementsPath != "" {
			resp.BuildCmd = fmt.Sprintf("pip install -r %s", shellQuote(requirementsPath))
			if data, err := downloader(requirementsPath); err == nil {
				requirementsContent = string(data)
			}
		} else if pyprojectPath != "" {
			resp.BuildCmd = "pip install ."
		} else {
			resp.BuildCmd = "pip install ."
		}

		pythonContent := ""
		if entryPath != "" {
			if data, err := downloader(entryPath); err == nil {
				pythonContent = string(data)
				if port := detectLiteralPort(pythonContent); port > 0 {
					resp.ServicePort = port
				}
			}
		}

		switch framework := detectPythonFramework(requirementsContent, pythonContent, managePath != ""); framework {
		case "django":
			if managePath != "" {
				resp.RunCmd = fmt.Sprintf("python %s runserver 0.0.0.0:%d", shellQuote(managePath), resp.ServicePort)
			}
		case "fastapi":
			modulePath := pythonModulePath(entryPath)
			appVar := detectPythonAppVar(pythonContent, "FastAPI", "app")
			if modulePath != "" {
				resp.RunCmd = fmt.Sprintf("uvicorn %s:%s --host 0.0.0.0 --port %d", modulePath, appVar, resp.ServicePort)
			}
		case "flask":
			modulePath := pythonModulePath(entryPath)
			appVar := detectPythonAppVar(pythonContent, "Flask", "app")
			if modulePath != "" {
				resp.RunCmd = fmt.Sprintf("flask --app %s:%s run --host=0.0.0.0 --port %d", modulePath, appVar, resp.ServicePort)
			}
		case "streamlit":
			if entryPath != "" {
				resp.RunCmd = fmt.Sprintf("streamlit run %s --server.address 0.0.0.0 --server.port %d", shellQuote(entryPath), resp.ServicePort)
			}
		default:
			if entryPath != "" {
				resp.RunCmd = fmt.Sprintf("python %s", shellQuote(entryPath))
			}
		}

		if resp.RunCmd == "" {
			resp.RunCmd = fmt.Sprintf("python %s", shellQuote(firstNonEmpty(mainPyPath, appPyPath, managePath)))
		}
		return resp, nil
	}

	procfilePath := findPathByBase(files, "Procfile")
	if procfilePath != "" {
		data, err := downloader(procfilePath)
		if err == nil {
			webCmd := detectProcfileWeb(string(data))
			if webCmd != "" {
				resp.RunCmd = webCmd
			}
		}
	}

	if resp.RunCmd == "" {
		resp.RunCmd = "npm start"
	}
	if resp.BuildCmd == "" {
		resp.BuildCmd = "npm install"
	}
	if resp.ContainerType == "" {
		resp.ContainerType = "javascript"
	}
	return resp, nil
}

func parseEnvFileContent(content string) []dto.CreateEnvVarRequest {
	var result []dto.CreateEnvVarRequest
	seen := make(map[string]struct{})

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		idx := strings.Index(line, "=")
		if idx < 0 {
			continue
		}

		key := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])
		if key == "" {
			continue
		}

		if len(value) >= 2 {
			if (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) || (strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
				value = value[1 : len(value)-1]
			}
		}

		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, dto.CreateEnvVarRequest{
			Key:      key,
			Value:    value,
			IsSecret: false,
		})
	}

	return result
}

func findPathByBase(files []string, name string) string {
	name = strings.ToLower(name)
	best := ""
	for _, file := range files {
		if strings.ToLower(path.Base(file)) != name {
			continue
		}
		if best == "" || rankPath(file) < rankPath(best) {
			best = file
		}
	}
	return best
}

func findPathWithSuffix(files []string, suffix string) string {
	suffix = strings.ToLower(suffix)
	best := ""
	for _, file := range files {
		if !strings.HasSuffix(strings.ToLower(file), suffix) {
			continue
		}
		if best == "" || rankPath(file) < rankPath(best) {
			best = file
		}
	}
	return best
}

func rankPath(file string) int {
	return strings.Count(file, "/")*1000 + len(file)
}

func inDir(dir, cmd string) string {
	if dir == "." || dir == "" {
		return cmd
	}
	return fmt.Sprintf("cd %s && %s", shellQuote(dir), cmd)
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}

func npmCommand(packageJSONPath, action string, includeInstall bool) string {
	dir := path.Dir(packageJSONPath)
	if dir == "." || dir == "" {
		if includeInstall {
			return fmt.Sprintf("npm install && npm %s", action)
		}
		return fmt.Sprintf("npm %s", action)
	}
	if includeInstall {
		return fmt.Sprintf("npm --prefix %s install && npm --prefix %s %s", shellQuote(dir), shellQuote(dir), action)
	}
	return fmt.Sprintf("npm --prefix %s %s", shellQuote(dir), action)
}

func isNodeFramework(deps, devDeps map[string]string, name string) bool {
	if deps != nil {
		if _, ok := deps[name]; ok {
			return true
		}
	}
	if devDeps != nil {
		if _, ok := devDeps[name]; ok {
			return true
		}
	}
	return false
}

func detectNodePort(scripts map[string]string) int {
	for _, script := range scripts {
		if port := detectLiteralPort(script); port > 0 {
			return port
		}
		re := regexp.MustCompile(`(?i)(?:--port(?:=|\s+)|-p\s+)(\d{2,5})`)
		match := re.FindStringSubmatch(script)
		if len(match) >= 2 {
			port, _ := strconv.Atoi(match[1])
			if port > 0 {
				return port
			}
		}
	}
	return 3000
}

func findGoMainFile(files []string, moduleDir string) string {
	candidates := make([]string, 0)
	for _, file := range files {
		if path.Base(file) != "main.go" {
			continue
		}
		if moduleDir == "." || moduleDir == "" || strings.HasPrefix(file, moduleDir+"/") || file == path.Join(moduleDir, "main.go") {
			candidates = append(candidates, file)
		}
	}
	if len(candidates) == 0 {
		return ""
	}

	best := candidates[0]
	for _, file := range candidates[1:] {
		if rankPath(file) < rankPath(best) {
			best = file
		}
	}
	return best
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func detectPythonFramework(requirementsContent, pythonContent string, hasManage bool) string {
	combined := strings.ToLower(requirementsContent + "\n" + pythonContent)
	switch {
	case hasManage || strings.Contains(combined, "django"):
		return "django"
	case strings.Contains(combined, "fastapi"):
		return "fastapi"
	case strings.Contains(combined, "flask"):
		return "flask"
	case strings.Contains(combined, "streamlit"):
		return "streamlit"
	default:
		return ""
	}
}

func detectPythonAppVar(content, framework, fallback string) string {
	re := regexp.MustCompile(`(?m)^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*` + regexp.QuoteMeta(framework) + `\s*\(`)
	match := re.FindStringSubmatch(content)
	if len(match) >= 2 {
		return match[1]
	}
	return fallback
}

func pythonModulePath(file string) string {
	if file == "" {
		return ""
	}
	return strings.TrimSuffix(strings.ReplaceAll(file, "/", "."), ".py")
}

func detectDockerRunCommand(content string) string {
	lines := strings.Split(content, "\n")
	entrypoint := ""
	cmd := ""
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "ENTRYPOINT "):
			entrypoint = parseDockerInstruction(strings.TrimSpace(line[len("ENTRYPOINT "):]))
		case strings.HasPrefix(upper, "CMD "):
			cmd = parseDockerInstruction(strings.TrimSpace(line[len("CMD "):]))
		}
	}

	switch {
	case entrypoint != "" && cmd != "":
		return strings.TrimSpace(entrypoint + " " + cmd)
	case entrypoint != "":
		return entrypoint
	default:
		return cmd
	}
}

func parseDockerInstruction(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "[") {
		var parts []string
		if err := json.Unmarshal([]byte(value), &parts); err == nil {
			return strings.Join(parts, " ")
		}
	}
	return strings.Trim(value, `"'`)
}

func parseGitHubRepo(repo string) (string, string, error) {
	repo = strings.TrimSpace(strings.TrimSuffix(repo, ".git"))
	if strings.Contains(repo, "://") {
		u, err := url.Parse(repo)
		if err != nil {
			return "", "", err
		}
		repo = strings.Trim(u.Path, "/")
	}
	if strings.HasPrefix(repo, "git@github.com:") {
		repo = strings.TrimPrefix(repo, "git@github.com:")
	}

	parts := strings.Split(strings.Trim(repo, "/"), "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid github repository")
	}
	return parts[0], parts[1], nil
}

func detectExposePort(content string) int {
	re := regexp.MustCompile(`(?im)^EXPOSE\s+(\d{2,5})`)
	match := re.FindStringSubmatch(content)
	if len(match) < 2 {
		return 0
	}
	port, _ := strconv.Atoi(match[1])
	return port
}

func detectLiteralPort(content string) int {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)port\s*[:=]\s*["']?(\d{2,5})["']?`),
		regexp.MustCompile(`:(\d{2,5})["']?\)`),
		regexp.MustCompile(`:(\d{2,5})["']?,`),
		regexp.MustCompile(`PORT\s*=\s*(\d{2,5})`),
	}

	for _, re := range patterns {
		match := re.FindStringSubmatch(content)
		if len(match) >= 2 {
			port, _ := strconv.Atoi(match[1])
			if port > 0 {
				return port
			}
		}
	}

	return 0
}

func detectProcfileWeb(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "web:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "web:"))
		}
	}
	return ""
}
