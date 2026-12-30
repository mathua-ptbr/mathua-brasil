# Algoritmo de Dinic

O algoritmo de Dinic aumenta ao longo dos caminhos mais curtos em uma rede em camadas e termina em um número limitado de fases.

## O grafo de níveis

A busca em largura rotula cada vértice com sua distância a partir da fonte. O grafo de níveis mantém apenas as arestas que avançam um nível, e um fluxo bloqueante satura todos os caminhos da fonte ao sorvedouro nele.

## A contagem de fases

A distância da fonte ao sorvedouro aumenta estritamente após cada fluxo bloqueante, então há no máximo \(n-1\) fases. Em uma rede de capacidade unitária, o limite melhora para \(O(\sqrt{E})\) fases.

## O tempo de execução

Cada fase custa \(O(VE)\) com uma rotina simples de fluxo bloqueante, resultando em \(O(V^2E)\) no total. O caso de capacidade unitária executa em \(O(E\sqrt{E})\), e é por isso que Dinic é a escolha padrão para emparelhamento como fluxo.

Para verificar seu entendimento, execute a busca em largura, veja a distância crescer e multiplique o custo da fase pelo número de fases.

O particionamento em camadas transforma um problema de fluxo em uma sequência de problemas de fluxo bloqueante acíclicos, e cada fase aumenta o comprimento do caminho mais curto.
