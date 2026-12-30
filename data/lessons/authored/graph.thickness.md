# Espessura de grafos

## Camadas planares

A espessura de um grafo é o menor número de subgrafos planares cuja união é o grafo inteiro. Cada camada deve ser planar, e toda aresta pertence a uma camada.

A espessura mede o quão distante um grafo está de ser planar. Um grafo planar tem espessura um.

## O limite de arestas

Um grafo planar com n pelo menos 3 tem no máximo 3n - 6 arestas. Dividir a contagem de arestas do grafo por esse limite e arredondar para cima fornece um limite inferior para a espessura.

O limite nem sempre é exato, mas é uma primeira estimativa confiável. Grafos completos frequentemente o atingem ou chegam perto dele.

## Grafos completos

A espessura de K_n cresce lentamente. Grafos completos pequenos têm espessura dois, e os maiores precisam de três ou mais camadas planares.

Verifique uma proposta de decomposição em camadas conferindo que cada camada é planar e que as camadas juntas contêm toda aresta exatamente uma vez.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
