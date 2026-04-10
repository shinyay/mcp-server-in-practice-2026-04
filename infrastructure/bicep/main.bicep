targetScope = 'resourceGroup'

@description('The location for all resources')
param location string = resourceGroup().location

@description('Base name for all resources')
param baseName string = 'mcpworkshop'

@description('GitHub token for MCP server')
@secure()
param githubToken string

// Container Registry
module acr 'modules/container-registry.bicep' = {
  name: 'acr-deployment'
  params: {
    name: '${baseName}acr'
    location: location
  }
}

// Container Apps Environment + App
module containerApp 'modules/container-app.bicep' = {
  name: 'container-app-deployment'
  params: {
    name: '${baseName}-mcp'
    location: location
    containerRegistryName: acr.outputs.name
    githubToken: githubToken
  }
}

// Cosmos DB
module cosmosDb 'modules/cosmos-db.bicep' = {
  name: 'cosmos-db-deployment'
  params: {
    name: '${baseName}-cosmos'
    location: location
  }
}

// AI Search
module aiSearch 'modules/ai-search.bicep' = {
  name: 'ai-search-deployment'
  params: {
    name: '${baseName}-search'
    location: location
  }
}

// Managed Identity
module identity 'modules/managed-identity.bicep' = {
  name: 'identity-deployment'
  params: {
    name: '${baseName}-identity'
    location: location
    cosmosDbAccountName: cosmosDb.outputs.accountName
    searchServiceName: aiSearch.outputs.name
  }
}

// Outputs
output containerAppUrl string = containerApp.outputs.url
output cosmosDbEndpoint string = cosmosDb.outputs.endpoint
output searchEndpoint string = aiSearch.outputs.endpoint
output acrLoginServer string = acr.outputs.loginServer
