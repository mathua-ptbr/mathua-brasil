# Busca linear por interpolação

Uma busca linear escolhe um comprimento de passo ao longo de uma direção de descida. Uma busca por interpolação ajusta um polinômio de grau baixo aos valores já amostrados e toma seu minimizador como o próximo teste.

## O primeiro teste

O passo inicial vem da iteração anterior ou de um passo unitário. Um ajuste quadrático pelos valores da função e da inclinação em zero e pelo valor no teste fornece o próximo candidato de forma fechada.

## As salvaguardas

A interpolação é limitada por um passo mínimo e um máximo, de modo que um ajuste ruim não pode produzir um teste absurdo. Um ajuste cúbico substitui o quadrático assim que dois pontos estão disponíveis.

## O teste de aceitação

Um teste é aceito quando satisfaz a diminuição suficiente e, para um método quase-Newton, a condição de curvatura. A interpolação continua até que ambas sejam satisfeitas ou o intervalo colapse.

Para verificar seu entendimento, reutilize o passo anterior, limite o passo e verifique a diminuição suficiente.

Uma busca linear por interpolação gasta alguns valores da função para encontrar um passo que satisfaça as mesmas condições que uma bissecção alcançaria mais lentamente.
