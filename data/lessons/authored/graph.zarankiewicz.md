# O problema de Zarankiewicz

O problema de Zarankiewicz pergunta qual é o número máximo de arestas em um grafo bipartido sem subgrafo bipartido completo de tamanho fixo. O caso \(K_{2,2}\) proíbe um ciclo de comprimento quatro.

## O subgrafo proibido

Um grafo bipartido livre de \(K_{s,t}\) não pode conter \(s\) vértices de um lado e \(t\) do outro que sejam todos adjacentes entre si. Para \(s=t=2\) o padrão proibido é um ciclo de comprimento quatro.

## A cota de Reiman

O número de arestas em um grafo livre de \(K_{2,2}\) com \(n\) vértices é no máximo \(\frac{n}{4}\left(1+\sqrt{4n-3}\right)\). A cota vem da contagem de caminhos de comprimento dois e da aplicação de convexidade.

## Contando ciclos de comprimento quatro

O grafo bipartido completo \(K_{n,n}\) contém \(\binom{n}{2}^2\) ciclos de comprimento quatro, um para cada par de vértices de cada lado. Remover arestas destrói ciclos, e a contagem extrema fica bem abaixo da do grafo completo.

Para verificar sua compreensão, desenhe o \(K_{s,t}\) proibido, conte os caminhos de comprimento dois e escolha dois vértices de cada lado.

O problema de Zarankiewicz mede quantas arestas um grafo bipartido pode ter antes que um padrão bipartido completo fixo apareça.
