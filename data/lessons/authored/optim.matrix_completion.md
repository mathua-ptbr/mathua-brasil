# Completamento de matrizes

O completamento de matrizes preenche as entradas ausentes de uma matriz de posto baixo a partir de poucas observações. A norma nuclear é o substituto convexo para o posto.

## Entradas observadas

Apenas algumas posições são conhecidas, e o modelo deve reproduzir cada uma delas. As posições restantes são livres, exceto pela penalidade estrutural.

## O substituto da norma nuclear

A norma nuclear é a soma dos valores singulares, que é a cota inferior convexa mais justa para o posto. Penalizá-la empurra a solução na direção de poucos valores singulares não nulos.

## Condições de recuperação

A recuperação exige que as observações estejam espalhadas pela matriz e que o posto seja pequeno. Quando ambas as condições valem, a solução pela norma nuclear é igual à verdadeira matriz de posto baixo.

Para verificar seu entendimento, conte as posições conhecidas, tome os valores absolutos da diagonal e conte os valores singulares não nulos.

As entradas observadas são restrições de igualdade e a norma nuclear é o objetivo. A solução é a matriz de posto baixo mais simples que concorda com o que foi visto.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
