# A função de Ackermann

A função de Ackermann é uma função recursiva que cresce mais rápido do que qualquer função recursiva primitiva. Sua definição é simples, mas os valores resultantes superam a notação de torre quase imediatamente.

## A definição

\(A(0,n)=n+1\), \(A(m+1,0)=A(m,1)\), e \(A(m+1,n+1)=A(m,A(m+1,n))\). A recursão aninha um nível mais fundo a cada passo.

## Crescimento

\(A(1,n)=n+2\), \(A(2,n)=2n+3\), e \(A(3,n)=2^{n+3}-3\). Até mesmo a quarta linha é uma torre de potências.

## Recursão não primitiva

A recursão primitiva limita o número de laços aninhados de antemão. O aninhamento de Ackermann depende da entrada, que é exatamente o que a recursão primitiva proíbe.

Para verificar sua compreensão, aplique os casos base, deduza as primeiras linhas e limite os laços primitivos.

A função de Ackermann é a testemunha padrão de que nem toda função computável é recursiva primitiva. A totalidade e o crescimento rápido coexistem com uma definição de três linhas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
