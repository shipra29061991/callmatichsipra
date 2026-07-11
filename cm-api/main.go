package main

import (
	"cm-api/auth"
	"cm-api/aws"
	database "cm-api/db"
	"cm-api/es"
	"cm-api/kube"
	"cm-api/repository"
	"cm-api/routes"
	"cm-api/utils"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		utils.Logger.Info("No .env file found, using system env")
	}

	time.Local = time.UTC
	ctx := context.Background()

	appEnv := utils.GetEnv("APP_ENV", "dev")

	ecrClient, err := aws.NewECRClient(ctx)

	if err != nil {
		utils.Logger.Error("failed to create ecr client", "error", err.Error())
		os.Exit(1)
	}

	db, err := database.Connect()

	if err != nil {
		utils.Logger.Error("failed to connect to database", "error", err.Error())
		os.Exit(1)
	}

	// auto migrate
	database.MigrateAll(db)

	kubeClient, kubeConfig, err := kube.NewClient(db, ecrClient)

	if err != nil {
		utils.Logger.Error("failed to create kube client", "error", err.Error())
		os.Exit(1)
	}

	if err := kubeClient.EnsureNamespaceExists(context.TODO(), kube.CmNamespace); err != nil {
		// fmt.Fprintf(os.Stderr, "failed to ensure namespace: %v\n", err)
		utils.Logger.Error("failed to ensure namespace", "error", err)
		os.Exit(1)
	}

	go kubeClient.StartDeploymentController()
	go kubeClient.StartJobController()
	go kubeClient.StartServiceController()

	// service event listner

	svcCtx, svcCancel := context.WithCancel(ctx)

	defer svcCancel()

	go kubeClient.ListenServiceEvents(svcCtx)

	r := gin.Default()

	api := r.Group("/apis")
	api.Use(auth.Cors())
	api.Use(kube.KubernetesClientMiddleware(kubeClient, kubeConfig))
	api.Use(aws.ECR(ecrClient))
	api.Use(database.DB(db))

	esUrl, ok := os.LookupEnv("ES_URL")

	if !ok {
		utils.Logger.Info("ES url not defined")
	}

	utils.Logger.Info("Es search connecting to ", "url", esUrl)

	esClient, err := es.NewClient(
		[]string{esUrl},
		"",
		"",
	)

	if err != nil {
		utils.Logger.Info("Es client not initiated")
		os.Exit(1)
	}

	api.Use(es.ElasticsearchMiddleware(esClient))

	builderRoutes := api.Group("/handler")

	rgroup := api.Group("/api", auth.JWTRefreshMiddleware(300*time.Minute))

	routes.RegisterEnvironmentRoutes(rgroup, db)
	routes.RegisterProjectRoutes(rgroup, db)
	routes.RegisterPrivateKeyConfigRoutes(rgroup, db)
	routes.RegisterProviderRoutes(rgroup, db)
	routes.RegisterInstanceTypeRoutes(rgroup, db)
	routes.RegisterServiceRoutes(rgroup, builderRoutes, db)
	routes.RegisterServiceEventRoutes(rgroup, db)
	routes.RegisterNotificationRoutes(rgroup, db)
	routes.RegisterOutputEndpointRoutes(rgroup, db)
	routes.RegisterMetrics(rgroup, db)
	routes.RegisterLogHandler(rgroup, esClient)
	// secret listing by service id
	routes.RegisterSecretRoutes(rgroup, db)
	// rgroup.GET("/logs", routes.StreamLogsWS)

	userRepo := repository.NewUserRepo(db)

	authhandler := auth.NewAuthHandler(db)

	auth.EnsureAdminUser(userRepo, "password")
	api.POST("/register", authhandler.Register)
	api.POST("/login", authhandler.Login)
	api.POST("/signup", authhandler.Signup)
	api.POST("/verify-email", authhandler.VerifyEmail)
	// GitHub OAuth login/signup has been replaced by GitHub App installation flow
	auth.RegisterGitHubOAuthAuthRoutes(api, db)
	auth.RegisterGoogleOAuthAuthRoutes(api, db)
	auth.RegisterMicrosoftOAuthAuthRoutes(api, db)
	auth.RegisterGitLabOAuthAuthRoutes(api, db)
	auth.RegisterBitbucketOAuthAuthRoutes(api, db)
	api.GET("/shell/ws", routes.PodShellWS())

	routes.RegisterGitHubRoutes(db, rgroup, api)
	routes.RegisterGitLabRoutes(db, rgroup, api)
	routes.RegisterBitbucketRoutes(db, rgroup, api)
	// r.GET("/me", auth.AuthMiddleware(), authhandler.Me)

	/* ------------------- Vite React ------------------- */
	var viteDist string
	if appEnv == "dev" {
		viteDist = "../cm-app/dist"
	}

	if appEnv == "prod" {
		viteDist = "/app/cm-app/dist"
	}

	indexFile := filepath.Join(viteDist, "index.html")

	// Serve Vite assets ONLY
	r.Static("/assets", filepath.Join(viteDist, "assets"))

	// Serve common root files
	r.StaticFile("/favicon.svg", filepath.Join(viteDist, "favicon.svg"))
	r.StaticFile("/robots.txt", filepath.Join(viteDist, "robots.txt"))

	// SPA fallback (NO wildcard routes)
	r.NoRoute(func(c *gin.Context) {

		utils.Logger.Debug("Logging no route", "route", c.Request.URL.Path)
		// Block API fallthrough
		if strings.HasPrefix(c.Request.URL.Path, "/apis") {
			if c.Request.Method == "OPTIONS" {
				c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
				c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Content-Length, Accept-Encoding")
				c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				c.Status(204)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"error": "API not found"})
			return
		}
		c.File(indexFile)
	})

	host := utils.GetEnv("HOST", "0.0.0.0")
	port := utils.GetEnv("PORT", "8000")

	addr := host + ":" + port

	r.Run(addr)

}
