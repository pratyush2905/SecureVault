import { createSlice } from '@reduxjs/toolkit'
import type { PayloadAction } from '@reduxjs/toolkit'

type AuthState = {
  token: string | null
  userId: string | null
  name: string | null
}

const initialState: AuthState = {
  token: localStorage.getItem('token'),
  userId: localStorage.getItem('user_id'),
  name: localStorage.getItem('name'),
}

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setAuth(state, action: PayloadAction<{ token: string; userId: string; name?: string }>) {
      state.token = action.payload.token
      state.userId = action.payload.userId
      state.name = action.payload.name || null
      localStorage.setItem('token', action.payload.token)
      localStorage.setItem('user_id', action.payload.userId)
      if (action.payload.name) localStorage.setItem('name', action.payload.name)
    },
    clearAuth(state) {
      state.token = null
      state.userId = null
      state.name = null
      localStorage.removeItem('token')
      localStorage.removeItem('user_id')
      localStorage.removeItem('name')
    },
  },
})

export const { setAuth, clearAuth } = authSlice.actions
export default authSlice.reducer


