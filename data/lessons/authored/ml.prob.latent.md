# Modelos de variáveis latentes

Um modelo de variáveis latentes explica as observações por meio de fatores não observados. Marginalizar esses fatores acopla os dados e torna a verossimilhança intratável na maioria dos casos interessantes.

## A verossimilhança marginal

A verossimilhança integra a conjunta sobre as variáveis latentes. A integral não tem forma fechada quando o modelo é não linear.

## Contagem de parâmetros

Um modelo com dimensão latente \(d\) e dimensão de observação \(m\) tem uma contagem de parâmetros que cresce com ambas. Essa contagem define a capacidade do modelo.

## Inferência

A maximização da esperança ou a inferência variacional preenche a lacuna deixada pela integral intratável. Ambas alternam entre inferir as variáveis latentes e atualizar os parâmetros.

Para verificar sua compreensão, escreva a integral, conte os parâmetros e execute um passo E.

As variáveis latentes compram estrutura ao preço de uma integral.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
