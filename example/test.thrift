struct BaseResponse {
    1: i64 status_code
    2: string status_message
}

struct CreateUserRequest {
    1: string name
    2: i32 age
}

struct CreateUserResponse {
    1: BaseResponse base (mp.ignore = "true")
    2: i64 id
} (mp.gen = "true")