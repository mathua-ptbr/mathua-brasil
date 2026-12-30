# Erros de arredondamento em ponto flutuante e épsilon de máquina

**Épsilon de máquina:** a diferença entre um e o próximo número de ponto flutuante representável, a unidade natural do erro de arredondamento que toda aritmética de máquina carrega.

## Armazenamento finito, números infinitos

Uma máquina armazena um número como um sinal, um significando de comprimento fixo e um expoente, de modo que apenas finitamente muitos reais são representáveis. Todo outro real é arredondado para o mais próximo, e o erro relativo desse arredondamento é de no máximo cerca da metade do épsilon de máquina. O comprimento do significando determina o épsilon, que é aproximadamente dez elevado a menos dezesseis para a usual precisão dupla.

## Resolvido: um número que não termina

Um décimo é um decimal finito, mas sua expansão binária nunca termina, então ele não pode ser armazenado exatamente. O valor armazenado é o double mais próximo, e a diferença é um erro de arredondamento da ordem do épsilon de máquina vezes um décimo. Somar um décimo dez vezes não dá exatamente um, o que é uma consequência direta desse arredondamento.

## O arredondamento não é associativo

Cada operação de ponto flutuante arredonda seu resultado, então reagrupar uma soma muda quais arredondamentos acontecem e pode mudar a resposta. Somar um número minúsculo a um número grande pode até perder o número minúsculo por completo, porque ele fica abaixo do último dígito do número grande. É por isso que a ordem de um cálculo faz parte do algoritmo, e não uma reflexão posterior.
