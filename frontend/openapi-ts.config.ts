import { defineConfig } from '@hey-api/openapi-ts'

export default defineConfig({
  input: '../backend/docs/swagger.yaml', // sign up at app.heyapi.dev
  output: 'src/client',
  plugins: ['@hey-api/client-axios'],
})
