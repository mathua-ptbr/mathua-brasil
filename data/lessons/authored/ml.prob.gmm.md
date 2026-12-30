# Modelos de mistura gaussiana

Uma mistura gaussiana escreve a densidade como uma soma ponderada de componentes gaussianas. Cada componente possui uma média e uma covariância, e os pesos formam um vetor de probabilidades.

## Contagem de parâmetros

Uma mistura de \(K\) componentes com covariância completa em \(d\) dimensões tem \(K(2d+1)\) parâmetros antes dos pesos. Os pesos acrescentam \(K-1\) valores livres.

## Responsabilidades

A responsabilidade de um componente é sua probabilidade a posteriori dado um ponto. As responsabilidades sobre todos os componentes somam um para cada ponto.

## A atualização do EM

O passo M define cada média como a média ponderada pelas responsabilidades. A covariância usa os mesmos pesos em torno dessa média.

Para verificar seu entendimento, conte médias e covariâncias, calcule uma responsabilidade e pondere a média.

Uma mistura modela uma densidade multimodal com peças gaussianas locais.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
