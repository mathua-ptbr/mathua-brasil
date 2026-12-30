# Descida do gradiente projetado

A descida do gradiente projetado dá um passo de gradiente e depois projeta o resultado de volta sobre o conjunto viável. Para um conjunto convexo, a projeção é única e o método herda a garantia de descida do passo irrestrito. É o método natural quando o conjunto viável é simples, como uma caixa ou uma bola.

## Projetando um ponto

A projeção é o ponto viável mais próximo na distância euclidiana. Para uma caixa, ela limita cada coordenada ao seu intervalo. Para uma bola, ela reescala o ponto de volta à fronteira quando ele está fora. Para um semiespaço, ela subtrai a violação ao longo da normal. Cada caso tem uma forma fechada, e é por isso que o método é prático.

## Dando um passo projetado

Calcule o passo de gradiente e depois projete o resultado. O objetivo não precisa diminuir ao longo do passo bruto, mas diminui ao longo do passo projetado quando o tamanho do passo é suficientemente pequeno e o conjunto é convexo. A projeção é o que restaura a viabilidade sem resolver um problema com restrições.

## Testando uma restrição de limite

Em um ótimo com restrições de limite, uma coordenada em seu limite inferior tem derivada parcial não negativa, e uma em seu limite superior tem derivada não positiva. Uma coordenada no interior tem derivada nula. Essas são as condições KKT especializadas para uma caixa, e elas fornecem um teste de otimalidade barato.

O gradiente projetado é a maneira mais barata de adicionar restrições quando a projeção é fácil. Seu teste de otimalidade é a condição KKT vista coordenada por coordenada.
