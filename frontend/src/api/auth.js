import request from '@/utils/request'

// 登录
export const login = (data) => {
  return request({
    url: '/api/v1/auth/login',
    method: 'post',
    data
  })
}

// 注册
export const register = (data) => {
  return request({
    url: '/api/v1/auth/register',
    method: 'post',
    data
  })
}

// 登出
export const logout = () => {
  return request({
    url: '/api/v1/auth/logout',
    method: 'post'
  })
}

// 获取用户信息
export const getUserProfile = () => {
  return request({
    url: '/api/v1/user/profile',
    method: 'get'
  })
}

// 更新用户信息
export const updateUserProfile = (data) => {
  return request({
    url: '/api/v1/user/profile',
    method: 'put',
    data
  })
}

// 修改密码
export const changePassword = (data) => {
  return request({
    url: '/api/v1/user/password',
    method: 'put',
    data
  })
}