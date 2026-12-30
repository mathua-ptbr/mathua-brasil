# Busca em largura

A busca em largura visita os vértices em camadas por distância. Ela encontra caminhos mínimos em um grafo não ponderado.

## Camadas

A origem está à distância 0. Seus vizinhos estão à distância 1. Todo vértice é alcançado por um caminho mínimo, de modo que sua distância é o número de camadas entre ele e a origem.

## A ordem da fila

Uma fila processa os vértices na ordem em que foram descobertos. Todos os vértices de uma mesma distância são processados antes de qualquer vértice da distância seguinte. A ordem de visita é, portanto, não decrescente em distância.

## Contando uma camada

O número de vértices a uma dada distância pode ser contado a partir do vetor de distâncias. Ele não é o mesmo que o número de vértices dentro dessa distância. A camada é exatamente o conjunto de vértices cuja distância é igual à distância alvo.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.

Uma resposta completa nomeia a relação, substitui os valores dados e enuncia o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de passar para a próxima questão.
