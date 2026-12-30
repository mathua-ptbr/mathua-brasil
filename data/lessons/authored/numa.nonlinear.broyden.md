# Método de Broyden

O método de Broyden atualiza uma matriz jacobiana aproximada por meio de uma correção de posto um, em vez de recalculá-la. Ele mantém convergência superlinear a uma fração do custo por passo.

## A atualização

\(B_{k+1}=B_k+\frac{(y_k-B_ks_k)s_k^{T}}{s_k^{T}s_k}\), em que \(s_k\) é o passo e \(y_k\) a variação do resíduo. A nova matriz satisfaz a condição secante.

## Custo

Um produto matriz-vetor e uma atualização de posto um por passo, de modo que o passo custa \(O(n^{2})\). Um passo de Newton denso custa \(O(n^{3})\).

## Compromisso

A convergência é superlinear, e não quadrática. O método é atraente quando a matriz jacobiana é cara e n é moderado.

Para verificar sua compreensão, forme a variação do resíduo, conte os produtos e indique a ordem de convergência.

Broyden substitui o cálculo de uma derivada por uma estimativa de posto um.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não convergir, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um erro de sinal ou de ordem das operações, não uma aproximação.
