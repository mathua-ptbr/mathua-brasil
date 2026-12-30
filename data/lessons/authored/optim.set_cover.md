# Cobertura de conjuntos

A cobertura de conjuntos escolhe a menor quantidade de conjuntos cuja união contém todos os elementos. É um programa inteiro com uma variável binária por conjunto e uma restrição de cobertura por elemento. A cobertura de vértices é o caso especial em que cada conjunto tem dois elementos, a saber, as extremidades de uma aresta.

## Testando uma cobertura

Para cada elemento, verifique se ao menos um conjunto escolhido o contém. Um único elemento não coberto desqualifica a seleção. O teste é um cálculo de união, e é a verificação de viabilidade tanto para o modelo inteiro quanto para qualquer heurística.

## Encontrando uma cobertura mínima

Para uma instância pequena, enumere subconjuntos de conjuntos em ordem crescente de tamanho e pare na primeira cobertura. Isso é exato e finito. Para instâncias maiores, a relaxação de PL fornece um limite inferior e uma escolha gulosa por cobertura fornece um limite superior, e os dois juntos limitam o ótimo.

## Comparando com uma cobertura de vértices

Uma cobertura de vértices é uma cobertura de conjuntos cujos elementos são arestas e cujos conjuntos são as estrelas em cada vértice. A redução mostra por que a cobertura de conjuntos é pelo menos tão difícil quanto a cobertura de vértices. Uma cobertura de um grafo por vértices é, portanto, um caso especial, e uma instância geral de cobertura de conjuntos não precisa vir de um grafo.

A cobertura de conjuntos é o modelo geral de cobertura por trás de muitos problemas de seleção. Sua relaxação de PL e seu limite guloso são os dois fatos mais usados na prática.
