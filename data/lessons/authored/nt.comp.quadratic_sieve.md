# O crivo quadrático

O crivo quadrático coleta valores suaves de um polinômio quadrático e os combina em uma congruência de quadrados. É o método clássico de fatoração subexponencial.

## A base de fatores

O algoritmo escolhe um limite de suavidade e mantém os primos para os quais n é um resíduo quadrático. Esses primos formam a base de fatores.

## Relações

Os valores do polinômio próximos da raiz quadrada de n são testados quanto à suavidade sobre a base de fatores. Cada valor suave fornece uma relação entre os expoentes.

## Álgebra linear

Os vetores de expoentes são reduzidos módulo dois. Uma dependência produz um produto de relações cujos expoentes são todos pares, portanto, um quadrado.

Para verificar sua compreensão, escolha um limite, calcule o valor do polinômio e reduza módulo dois.

O crivo quadrático é um encadeamento que vai de valores suaves até uma dependência linear, e cada etapa é mais barata do que a divisão por tentativa em entradas grandes.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
