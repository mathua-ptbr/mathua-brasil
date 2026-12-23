# Redução de Linhas e Formas Escalonadas

A redução de linhas é o algoritmo padrão para resolver um sistema linear. Ela substitui as equações originais por equações equivalentes mais simples, de modo que o conjunto solução não muda.

## Operações Elementares sobre Linhas

Três operações preservam o conjunto solução de um sistema linear. Trocar duas linhas de posição, multiplicar uma linha por um escalar não nulo e somar a uma linha um múltiplo de outra linha. Cada operação pode ser desfeita, portanto todo sistema intermediário é equivalente ao original.

Em uma matriz aumentada, essas operações atuam sobre linhas inteiras. A barra vertical separa a matriz dos coeficientes das constantes, e é apenas um lembrete visual de que a última coluna não é um coeficiente.

## Forma Escalonada

Uma matriz está na forma escalonada quando toda linha não nula começa com um pivô igual a um, o pivô de uma linha inferior está à direita do pivô da linha acima dela, e as linhas nulas ficam na parte de baixo. As entradas líderes são os pivôs. O número de pivôs é o posto da matriz dos coeficientes.

A eliminação de Gauss chega à forma escalonada. Continuar a zerar as entradas acima de cada pivô leva à forma escalonada reduzida por linhas, na qual cada pivô é a única entrada não nula de sua coluna.

## Leitura das Soluções a partir de uma Matriz Reduzida

Na forma escalonada reduzida por linhas, as colunas dos pivôs nomeiam as variáveis básicas e as demais colunas nomeiam as variáveis livres. Passe cada variável livre para o lado direito e leia as variáveis básicas a partir das linhas. Se uma linha apresentar `0 = 1`, o sistema é inconsistente. Se não houver variáveis livres, a solução é única.
