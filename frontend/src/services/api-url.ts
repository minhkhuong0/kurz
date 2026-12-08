import api from './api.ts'

export default {
  createCode(data: string) {
    return api().post('/api/url', data)
  }
}
