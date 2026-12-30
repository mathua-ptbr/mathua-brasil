# Coberturas por cliques

## Cliques

Uma clique é um conjunto de vértices no qual todo par é adjacente. Uma cobertura por cliques particiona os vértices em cliques. O número mínimo de cliques é o número de cobertura por cliques.

Uma única clique cobre todos os vértices quando o grafo é completo. Um grafo vazio precisa de uma clique por vértice.

## Coberturas

Uma cobertura por cliques é uma partição, então cada vértice pertence a exatamente uma clique. Uma cobertura com menos cliques é melhor. O mínimo é o número de cobertura por cliques.

Verifique uma cobertura proposta conferindo se cada parte é uma clique e se as partes são disjuntas e cobrem todos os vértices.

## Coloração do complemento

Uma clique em um grafo é um conjunto independente no complemento. Uma cobertura por cliques do grafo é, portanto, uma coloração do complemento. O número de cobertura por cliques é igual ao número cromático do complemento.

Essa dualidade transforma um problema de clique em um problema de coloração. Use o grafo menor ou mais simples para calcular a resposta.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
