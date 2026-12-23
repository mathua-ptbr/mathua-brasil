# Polígonos estrelados

Um polígono estrelado conecta cada \(k\)-ésimo vértice de um \(n\)-gono regular. Quando \(k\) e \(n\) têm um fator em comum, a figura se divide em vários ciclos.

## O passo

A notação \(\{n/k\}\) registra \(n\) vértices unidos em passos de \(k\). O passo é tomado módulo \(n\).

## Os ciclos

O número de ciclos separados é o máximo divisor comum de \(n\) e \(k\).

## O ângulo de giro

Cada aresta gira \(2\pi k/n\), então um único ciclo fechado precisa de \(n/\gcd(n,k)\) arestas.

Para verificar sua compreensão, leia a notação, calcule o MDC e determine o giro.

Um polígono estrelado é determinado pelo seu número de vértices e pelo seu passo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
