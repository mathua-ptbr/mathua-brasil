# O Teorema do Valor Intermediário

**Teorema do valor intermediário:** uma função contínua em um intervalo fechado e limitado assume todos os valores entre os valores de suas extremidades, de modo que, se as extremidades estiverem em lados opostos de um valor-alvo, existe um ponto em que a função é igual a ele.

## O enunciado

Se uma função é contínua no intervalo fechado de a a b, e y é qualquer número entre os valores da função em a e em b, então existe um ponto do intervalo em que a função é igual a y. Em particular, se os dois valores das extremidades tiverem sinais opostos, a função tem uma raiz no intervalo. A continuidade é essencial: uma função que salta sobre o valor-alvo em um único ponto pode ter valores de extremidade em lados opostos do alvo sem nenhum ponto em que ele seja atingido.

## Demonstração por bisseção

Suponha que a função esteja abaixo do alvo na extremidade esquerda e acima dele na extremidade direita. Divida o intervalo pela metade; a metade que ainda tem a função abaixo em sua extremidade esquerda e acima em sua extremidade direita é mantida, e a outra é descartada. Isso produz intervalos fechados e limitados encaixados, de comprimento que se reduz à metade. O ponto comum a eles é o único candidato, e a continuidade nesse ponto força o valor a ser igual ao alvo, já que as extremidades esquerdas têm valores abaixo do alvo e as extremidades direitas têm valores acima dele, e ambos os tipos de extremidade convergem para o ponto comum.

## Consequências

O teorema é, disfarçado, um teorema de existência de raízes e de pontos fixos. Ele mostra que todo polinômio de grau ímpar tem uma raiz real, que uma função contínua que leva um intervalo em si mesmo tem um ponto fixo quando as extremidades estão ordenadas de modo adequado, e que a imagem contínua de um intervalo é novamente um intervalo. Sua limitação é que ele prova a existência sem localizar o ponto, e é por isso que o método da bisseção é executado em seguida para aproximar a raiz até uma tolerância desejada.
