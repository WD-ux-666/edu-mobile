export interface ApiResp<T = any>{
    code: number;
    message: string;
    data?:T
}

const BASE_URL = ''

export function request<T = any>(
    path: string,
    options: {method?: 'GET'|'POST';data?:any} = { }
): Promise<T> {
    const {method = 'GET',data} = options
    const token = uni.getStorageSync('token')

    return new Promise((resolve,reject) =>{
        uni.request({
            url: BASE_URL +path,
            method,
            data,
            header: {
                'Content-Type':'application/json',
                Authorization:token ? 'Bearer ' + token :''
            },
            success: (res) =>{
                const body = res.data as ApiResp<T>

                if(res.statusCode ===401){
                    uni.removeStorageSync('token')
                    uni.showToast({title:body.message || '登录已过期',icon:'none'})
                    setTimeout(() => {
                        uni.reLaunch({url:'/pages/login/login'})
                    },800)
                    reject(body)
                    return
                }

                if(res.statusCode === 200 && body.code ===0) {
                    resolve(body.data as T)
                    return
                }

                uni.showToast({title:body.message || '请求失败', icon :'none'})
                reject(body)
            },
            fail: (err) =>{
                uni.showToast({title:'网络异常', icon :'none'})
                reject(err)
            }
        })
    })
}

export const get = < T = any>(path: string,data?:any) =>
    request<T>(path,{method:'GET',data})

export const post = <T = any>(path:string,data?:any) =>
    request<T>(path,{method:'POST',data})