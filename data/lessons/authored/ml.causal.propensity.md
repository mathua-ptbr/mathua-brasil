# Escores de propensão

O escore de propensão é a probabilidade de tratamento dadas as covariáveis. Condicionar a ele equilibra as covariáveis entre os grupos de tratamento e controle.

## O escore

Um modelo logístico é a estimativa usual. O escore é um resumo unidimensional de muitas covariáveis.

## Ponderação inversa

As unidades tratadas são ponderadas por \(1/e(x)\) e os controles por \(1/(1-e(x))\). Os pesos reconstroem uma população na qual o tratamento é independente das covariáveis.

## Emparelhamento

O emparelhamento por vizinho mais próximo forma pares de unidades com escores próximos. A verificação de equilíbrio compara as médias das covariáveis após o emparelhamento.

Para verificar sua compreensão, ajuste o modelo, pondere os tratados e encontre um vizinho.

O escore de propensão comprime o confundimento em uma dimensão.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
