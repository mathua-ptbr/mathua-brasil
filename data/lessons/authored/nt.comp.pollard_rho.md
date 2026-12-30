# Pollard rho

O método rho de Pollard encontra um fator iterando um polinômio módulo n e procurando um ciclo. Um MDC revela o fator quando o ciclo se fecha módulo um primo, mas não módulo o outro.

## A iteração

A sequência começa em um valor pequeno e leva x a x ao quadrado mais c módulo n. A constante c é escolhida para evitar comportamento degenerado.

## O passo do MDC

A cada passo o algoritmo toma a diferença de dois valores da sequência e um MDC com n. Um MDC não trivial é um fator.

## O custo esperado

Um ciclo módulo um fator primo p aparece após cerca de raiz quadrada de p passos. O custo, portanto, depende do menor fator, não de n.

Para verificar seu entendimento, eleve ao quadrado e some, tome uma diferença e tome uma raiz quadrada.

O método rho de Pollard converte um problema de fatoração em um problema de colisão, e as colisões chegam após um número de passos da ordem da raiz quadrada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
