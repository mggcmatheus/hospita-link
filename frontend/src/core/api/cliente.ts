import axios from 'axios'

const cliente = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
})

// Interceptor para adicionar token de autenticação (futuro)
cliente.interceptors.request.use(
  (config) => {
    // TODO: Adicionar token JWT quando autenticação estiver implementada
    // const token = localStorage.getItem('token')
    // if (token) {
    //   config.headers.Authorization = `Bearer ${token}`
    // }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Interceptor para tratamento de erros
cliente.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response) {
      // Erro da API
      return Promise.reject(error.response.data)
    } else if (error.request) {
      // Erro de rede
      return Promise.reject({ erro: 'Erro de conexão com o servidor' })
    } else {
      // Outro erro
      return Promise.reject({ erro: error.message })
    }
  }
)

export default cliente

