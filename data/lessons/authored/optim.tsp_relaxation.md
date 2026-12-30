# Relaxações do problema do caixeiro viajante

O problema do caixeiro viajante pede o passeio mais curto que visita cada cidade uma vez. Sua relaxação padrão atribui duas arestas a cada cidade, o que permite um conjunto de subtours disjuntos em vez de um único passeio.

## A relaxação de grau

A relaxação de designação é fácil e seu limitante costuma ser fraco. A folga vem de soluções formadas por vários ciclos disjuntos, cada um satisfazendo localmente as restrições de grau.

## Eliminação de subtours

Um corte proíbe que um subconjunto de cidades forme um ciclo fechado. Há exponencialmente muitos subconjuntos, então os cortes são separados sob demanda por meio de um cálculo de corte mínimo.

## A escada de força

Adicionar cortes de subtour, depois desigualdades de corte e, em seguida, desigualdades gerais de blossom aperta o limitante passo a passo. Cada nível custa uma rotina de separação mais difícil e compra uma folga menor.

Para verificar seu entendimento, atribua duas arestas por cidade, separe um subconjunto de cidades e adicione cortes de subtour.

A relaxação do caixeiro viajante é um problema de grau mais eliminação de ciclos, e o valor de uma família de cortes é medido por quanto da folga ela fecha.
