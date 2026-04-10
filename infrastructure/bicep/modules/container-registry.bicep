@description('Name of the Azure Container Registry')
param name string

@description('Location for the resource')
param location string

resource acr 'Microsoft.ContainerRegistry/registries@2023-07-01' = {
  name: name
  location: location
  sku: {
    name: 'Basic'
  }
  properties: {
    adminUserEnabled: true // Enabled for workshop simplicity
  }
}

output name string = acr.name
output loginServer string = acr.properties.loginServer
output id string = acr.id
