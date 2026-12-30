# O esquema implícito para o calor

O esquema implícito para o calor avalia o operador espacial no novo nível de tempo. Ele é incondicionalmente estável, ao custo de resolver um sistema linear a cada passo.

## O sistema

A atualização é \((I-rL)u^{n+1}=u^{n}\), onde \(L\) é a matriz de segundas diferenças. Em uma dimensão a matriz é tridiagonal e o algoritmo de Thomas custa \(O(n)\).

## Estabilidade

O fator de amplificação é \(1/(1+4r\sin^{2}(\theta/2))\), cujo módulo nunca excede um. Qualquer passo positivo é estável.

## Precisão

O esquema é de primeira ordem no tempo e de segunda ordem no espaço, e passos grandes borram características nítidas. Estabilidade não implica precisão.

Para verificar seu entendimento, monte a matriz implícita, escreva o fator de amplificação e indique a ordem no tempo.

A difusão implícita remove o limite de passo e acrescenta uma resolução de sistema linear.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
