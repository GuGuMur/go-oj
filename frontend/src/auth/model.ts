export const ACCESS_ENUM = {
  NOT_LOGIN: "notlogin",
  USER: "user",
  ADMIN: "admin",
}

export type AccessEnumType = (typeof ACCESS_ENUM)[keyof typeof ACCESS_ENUM]
