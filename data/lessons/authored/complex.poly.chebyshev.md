# Polinômios de Chebyshev

Os polinômios de Chebyshev satisfazem \(T_n(\cos \theta)=\cos(n\theta)\), o que fixa seus valores em 1, -1 e 0.

## Definição

A recorrência \(T_{0}=1\), \(T_{1}=z\), \(T_{n+1}=2zT_{n}-T_{n-1}\) produz um polinômio de grau \(n\).

## Valores em 1 e -1

\(T_{n}(1)=1\) e \(T_{n}(-1)=(-1)^{n}\), porque o cosseno assume esses valores nos extremos.

## Valores em zero

\(T_{n}(0)=0\) para \(n\) ímpar, enquanto para \(n\) par é \((-1)^{n/2}\).

Para verificar seu entendimento, aplique a recorrência, calcule o valor em um e teste o grau ímpar.

A identidade do cosseno converte a paridade trigonométrica em valores polinomiais.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com valores menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
