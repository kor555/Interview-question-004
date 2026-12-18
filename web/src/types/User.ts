export interface UserEntity{
    user_data:   UserData  
	user_profile: UserProfile
}

export interface UserData {
    id: number
    name: string
    surname: string
    email: string
    phone: string
    birth_date: string
    occupation: string
    gender: string
}

export interface UserProfile {
    user_id: number
    filename: string
    filetype: string
    size: number
    filedata: string
}