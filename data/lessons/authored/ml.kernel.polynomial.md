# Kernels polinomiais

Um kernel polinomial eleva a potência uma combinação afim do produto interno. Ele corresponde a um espaço de características finito de monômios até um grau fixo.

## A fórmula

O kernel é \((x\cdot y+c)^d\) com grau \(d\) e deslocamento \(c\). O deslocamento acrescenta monômios de grau inferior.

## A contagem de características

Monômios homogêneos de grau \(d\) em \(n\) variáveis totalizam \(\binom{n+d-1}{d}\). O espaço polinomial completo acrescenta os graus inferiores.

## O grau

Um grau mais alto amplia a classe de hipóteses. O custo cresce com o número de monômios, então o grau é um controle de capacidade.

Para verificar seu entendimento, calcule o valor do kernel, conte os monômios homogêneos e aumente o grau.

Um kernel polinomial faz o produto interno calcular uma expansão em monômios de forma implícita.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
