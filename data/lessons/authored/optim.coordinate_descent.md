# Descida por coordenadas

A descida por coordenadas avança ao longo de uma coordenada por vez, mantendo as demais fixas. Cada subproblema é unidimensional, muitas vezes com solução em forma fechada, de modo que o método é barato por passo e fácil de implementar. Ele pode estagnar em um ponto que é mínimo ao longo de cada coordenada e, ainda assim, não é um mínimo local.

## Dando um passo em uma coordenada

Fixe todas as variáveis exceto uma e minimize a função unidimensional resultante. Para uma função quadrática, o minimizador é menos a derivada parcial dividida pela curvatura da diagonal. Atualize apenas essa coordenada e passe para a seguinte. A função objetivo nunca aumenta, o que confere ao método sua estabilidade.

## Escolhendo a próxima coordenada

A ordem cíclica é a regra mais simples e a mais fácil de analisar. Uma regra gulosa escolhe a coordenada com a maior derivada parcial, o que costuma reduzir a função objetivo mais rapidamente. A ordem aleatória evita os piores ciclos e é comum em contextos de grande escala. A escolha altera a velocidade, não os pontos fixos.

## Testando um mínimo por coordenadas

Um ponto é mínimo por coordenadas quando todas as derivadas parciais são nulas, desde que cada subproblema unidimensional seja suave. Quando um subproblema é não suave, o teste usa o subdiferencial dessa coordenada. A minimalidade por coordenadas é mais fraca que a estacionariedade no sentido do gradiente completo apenas no caso não suave; para funções suaves, as duas coincidem.

A descida por coordenadas transforma um problema multivariado em uma sequência de problemas escalares. Sua simplicidade é real, e sua fraqueza também, quando as coordenadas interagem fortemente.
