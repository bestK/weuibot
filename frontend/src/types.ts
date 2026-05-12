export interface Config {
  server: { port: number }
  auth: { bearer_token: string }
  ai: {
    provider: string
    api_key: string
    model: string
    base_url: string
    mode: string
  }
  hook: {
    enabled: boolean
    script_path: string
  }
  log: {
    level: string
    file_path: string
    console: boolean
    ai: { enabled: boolean }
    request: { enabled: boolean }
    rotation: {
      max_size: number
      max_backups: number
      max_age: number
      compress: boolean
    }
  }
}