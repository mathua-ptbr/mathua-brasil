# Decomposição de Gauss-Seidel

O método de Gauss-Seidel atualiza as coordenadas uma de cada vez e usa cada novo valor imediatamente. A estrutura triangular substitui a decomposição diagonal do método de Jacobi.

## Decomposição

Escreva a matriz como uma parte triangular inferior mais um resto triangular superior. A iteração resolve um sistema triangular a cada varredura.

## Ordenação

O resultado depende da ordem das coordenadas, porque os novos valores entram nas atualizações seguintes. Uma varredura para frente e uma varredura para trás produzem iterados diferentes.

## Convergência

O método de Gauss-Seidel converge para matrizes simétricas positivas definidas. Sua taxa assintótica costuma ser cerca do dobro da do método de Jacobi para o mesmo problema.

Para verificar seu entendimento, tome o triângulo inferior, escolha uma direção de varredura e use a definição positiva.

Usar os novos valores imediatamente não custa armazenamento e geralmente reduz pela metade o número de iterações.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não convergir, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
