@description('Name of the Azure AI Search service')
param name string

@description('Location for the resource')
param location string

resource searchService 'Microsoft.Search/searchServices@2023-11-01' = {
  name: name
  location: location
  sku: {
    name: 'basic'
  }
  properties: {
    replicaCount: 1
    partitionCount: 1
    hostingMode: 'default'
    semanticSearch: 'standard'
  }
}

output name string = searchService.name
output endpoint string = 'https://${searchService.name}.search.windows.net'
output id string = searchService.id
