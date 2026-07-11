import type { createPrivateKeyDto } from "../models/settings";
import { apiFetch } from "./apiFetch";


export async function listPrivateKeys() {
    
    let res = await apiFetch("/private-keys",{
        "method": "GET"
    });


    return res;

}

export async function createPrivateKey(data: createPrivateKeyDto, type: string){

    let res = await apiFetch("/private-keys",{
        "method": "POST",
        "body": JSON.stringify(data)
    })

    return res;

}


export async function deletePrivateKeyApi(id: String) {
    
    let res = await apiFetch(`/private-keys/${id}`,{
        "method": "DELETE"
    })

    return res;

}

export async function getPrivateKey(id: string) {
    let res = await apiFetch(`/private-keys/${id}`, {
        "method": "GET"
    });
    return res;
}

export async function updatePrivateKey(id: string, data: createPrivateKeyDto, type: string) {
    
    if(type=="text"){
        let res = await apiFetch(`/private-keys/${id}`, {
            "method": "PUT",
            "body": JSON.stringify(data)
        });
        return res;
    }

    if(type=="file"){

        let res = await apiFetch(`/private-keys/${id}`, {
            "method": "PUT",
            headers:{
                "Content-Type": "multipart/form-data"
            },
            "body": {
                username: data.username,
                privateKeyFile: data.privateKeyFile
            }
        })
        return res;

    }

    
}

export async function listUsernames(){
    
    let res = await apiFetch("/private-keys/usernames",{
        "method": "GET"
    })

    return res;

}

export async function listInstanceTypes(serviceType?: string) {
    const suffix = serviceType ? `?serviceType=${encodeURIComponent(serviceType)}` : "";
    let res = await apiFetch(`/instance-types${suffix}`, {
        "method": "GET"
    })

    return res;
}

export async function listProviders() {
    let res = await apiFetch("/providers", {
        "method": "GET"
    });

    return res;
}

export async function listProviderRepositories(providerId: number) {
    let res = await apiFetch(`/providers/${providerId}/repositories`, {
        "method": "GET"
    });

    return res;
}

export async function inspectProviderRepository(providerId: number, repo: string, branch?: string) {
    const params = new URLSearchParams({ repo });
    if (branch) {
        params.set("branch", branch);
    }

    let res = await apiFetch(`/providers/${providerId}/repository-inspect?${params.toString()}`, {
        "method": "GET"
    });

    return res;
}

export async function setProviderDefault(providerId: number) {
    let res = await apiFetch(`/providers/${providerId}/default`, {
        "method": "POST"
    });

    return res;
}

export async function deleteProvider(providerId: number) {
    let res = await apiFetch(`/providers/${providerId}`, {
        "method": "DELETE"
    });

    return res;
}
