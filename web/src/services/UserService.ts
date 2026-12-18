import type { UserEntity } from "@/types/User";
import CreateAxiosInstance from "./rest";

const API_GROUP = '/user'

async function SaveUser(payload: UserEntity) {
    const axiosInstance = CreateAxiosInstance()
    return await axiosInstance.post(API_GROUP, payload)
}

export default {
    SaveUser
}