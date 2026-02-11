import router from "@/router";
import { ACCESS_ENUM } from "./model";
import { type UserInfo } from "@/stores/userInfo";
import { useToken } from "@/composables/useStorage";

export const checkAuth = (user: UserInfo | null, requiredAccess = ACCESS_ENUM.NOT_LOGIN) => {
  const userAccess = user?.role ?? ACCESS_ENUM.NOT_LOGIN;

  switch (requiredAccess) {
    case ACCESS_ENUM.NOT_LOGIN:
      return true;
    case ACCESS_ENUM.USER:
      return userAccess !== ACCESS_ENUM.NOT_LOGIN;
    case ACCESS_ENUM.ADMIN:
      return userAccess === ACCESS_ENUM.ADMIN;
    default:
      return false;
  }
}

export const logout = () => {
  const { clearToken } = useToken()
  clearToken()
}

