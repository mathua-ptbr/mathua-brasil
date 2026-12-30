# Priores de Dirichlet

Uma distribuição de Dirichlet é um prior sobre vetores de probabilidade. Cada componente tem uma marginal Gama, e a concentração total controla o quanto o vetor se afasta de sua média.

## O vetor de parâmetros

Uma Dirichlet sobre \(k\) categorias tem \(k\) parâmetros positivos. A soma dos parâmetros é a concentração.

## A média

A componente \(i\) tem média \(\alpha_i/\alpha_0\), onde \(\alpha_0\) é a concentração total. As médias somam um por construção.

## Conjugação

Observações multinomiais somam-se aos parâmetros correspondentes. A posterior permanece Dirichlet, e é por isso que o prior é conveniente para modelos de tópicos.

Para verificar seu entendimento, conte os parâmetros, calcule a média e some as contagens.

A Dirichlet é o prior natural para pesos que devem somar um.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
