# O esquema explícito do calor

O esquema explícito do calor avança cada nó a partir de seus dois vizinhos no nível de tempo anterior. É simples, mas seu passo de tempo está atrelado ao quadrado do espaçamento.

## A atualização

\(u_i^{n+1}=u_i^n+r(u_{i+1}^n-2u_i^n+u_{i-1}^n)\) com \(r=\alpha\Delta t/\Delta x^{2}\). O estêncil tem três pontos de largura.

## Estabilidade

O esquema é estável apenas quando \(r\le 1/2\), isto é, \(\Delta t\le\Delta x^{2}/(2\alpha)\). Reduzir o espaçamento à metade divide por quatro o passo admissível.

## Custo

Cada passo é barato e paralelo, mas o número de passos cresce como \(1/\Delta x^{2}\). O trabalho total, portanto, cresce como \(1/\Delta x^{4}\) para um tempo final fixo.

Para verificar sua compreensão, escreva o estêncil de três pontos, limite r a um meio e conte os passos.

A difusão explícita é simples de codificar e cara de refinar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
