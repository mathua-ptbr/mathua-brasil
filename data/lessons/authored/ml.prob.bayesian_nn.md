# Redes neurais bayesianas

Uma rede neural bayesiana coloca uma distribuição sobre os pesos em vez de uma estimativa pontual. As previsões fazem a média sobre essa distribuição, de modo que o modelo reporta incerteza além de um valor.

## A posteriori sobre os pesos

A posteriori é proporcional à verossimilhança vezes a priori. Ela é intratável para qualquer rede com uma camada oculta.

## Média preditiva

A distribuição preditiva faz a média da saída da rede sobre amostras de pesos da posteriori. Uma estimativa de Monte Carlo usa \(m\) amostras.

## Incerteza

A incerteza aleatória vem do modelo de ruído. A incerteza epistêmica vem da dispersão da posteriori e diminui com mais dados.

Para verificar seu entendimento, escreva a regra de Bayes, faça a média sobre as amostras e separe os dois tipos.

As redes neurais bayesianas transformam o ajuste de pesos em inferência sobre a posteriori.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
