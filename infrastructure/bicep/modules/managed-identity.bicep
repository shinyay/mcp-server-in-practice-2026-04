@description('Name of the managed identity')
param name string

@description('Location for the resource')
param location string

@description('Name of the Cosmos DB account for role assignment')
param cosmosDbAccountName string

@description('Name of the AI Search service for role assignment')
param searchServiceName string

// User-Assigned Managed Identity
resource identity 'Microsoft.ManagedIdentity/userAssignedIdentities@2023-01-31' = {
  name: name
  location: location
}

// Reference existing Cosmos DB account
resource cosmosAccount 'Microsoft.DocumentDB/databaseAccounts@2023-04-15' existing = {
  name: cosmosDbAccountName
}

// Reference existing Search service
resource searchService 'Microsoft.Search/searchServices@2023-11-01' existing = {
  name: searchServiceName
}

// Cosmos DB Data Contributor role (00000000-0000-0000-0000-000000000002 is the built-in Cosmos DB data contributor)
resource cosmosRoleAssignment 'Microsoft.DocumentDB/databaseAccounts/sqlRoleAssignments@2023-04-15' = {
  parent: cosmosAccount
  name: guid(cosmosAccount.id, identity.id, 'cosmos-data-contributor')
  properties: {
    roleDefinitionId: '${cosmosAccount.id}/sqlRoleDefinitions/00000000-0000-0000-0000-000000000002'
    principalId: identity.properties.principalId
    scope: cosmosAccount.id
  }
}

// Search Index Data Contributor role assignment
// Role ID: 8bbe5a00-799e-43f5-93ac-243d3dce84a7
resource searchRoleAssignment 'Microsoft.Authorization/roleAssignments@2022-04-01' = {
  name: guid(searchService.id, identity.id, 'search-index-data-contributor')
  scope: searchService
  properties: {
    roleDefinitionId: subscriptionResourceId(
      'Microsoft.Authorization/roleDefinitions',
      '8bbe5a00-799e-43f5-93ac-243d3dce84a7'
    )
    principalId: identity.properties.principalId
    principalType: 'ServicePrincipal'
  }
}

output name string = identity.name
output principalId string = identity.properties.principalId
output clientId string = identity.properties.clientId
output id string = identity.id
