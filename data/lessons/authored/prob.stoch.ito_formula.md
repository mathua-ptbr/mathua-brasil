# A fórmula de Itô

A fórmula de Itô é a regra da cadeia para integrais estocásticas. Um termo de segunda derivada aparece porque a variação quadrática não se anula.

## Enunciado

Para \(f\) duas vezes diferenciável, \(df(B_t)=f'(B_t)dB_t+\tfrac12 f''(B_t)dt\). O termo extra é a correção de Itô.

## A correção

A correção integra a segunda derivada em relação à variação quadrática. É o que mantém \(B_t^2-t\) um martingal.

## Verificação resolvida

Tomando \(f(x)=x^2\), obtém-se \(d(B_t^2)=2B_t dB_t+dt\), de modo que \(B_t^2-t\) tem deriva zero.

Para verificar seu entendimento, escreva o termo da primeira derivada, integre em relação ao tempo e aplique f(x)=x ao quadrado.

A fórmula de Itô é a regra da cadeia com uma correção de deriva.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
