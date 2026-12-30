# A decomposição em valores singulares

Toda matriz se fatora como \(A=U\Sigma V^{T}\) com fatores ortogonais e uma matriz diagonal \(\Sigma\) de valores singulares não negativos. A fatoração revela de uma só vez o posto, a imagem e o condicionamento.

## Valores singulares

Os valores singulares são as raízes quadradas dos autovalores de \(A^{T}A\). Há \(\min(m,n)\) deles, contados com multiplicidade.

## Posto baixo

Valores singulares nulos marcam direções que a matriz anula. Uma SVD truncada mantém os k maiores valores e fornece a melhor aproximação de posto k na norma de Frobenius.

## Cálculo

A bidiagonalização de Golub-Kahan seguida de QR implícito é o algoritmo denso padrão. Seu custo é \(O(mn^{2})\) quando \(m\ge n\).

Para verificar sua compreensão, relacione os valores aos autovalores, identifique as direções nulas e bidiagonalize a matriz.

A SVD separa o que uma matriz estica de quanto ela estica.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
