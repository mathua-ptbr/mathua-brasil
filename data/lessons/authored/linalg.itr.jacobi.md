# Separação de Jacobi

A separação de Jacobi resolve um sistema linear atualizando cada coordenada a partir da iteração anterior. A parte diagonal é invertida enquanto a parte fora da diagonal é aplicada explicitamente.

## Separação

Escreva a matriz como uma parte diagonal mais um resto. A iteração aplica a inversa da diagonal ao lado direito menos o resto multiplicado pelo vetor atual.

## Atualizações

Cada coordenada é atualizada simultaneamente, de modo que uma varredura custa um produto matriz-vetor mais uma resolução diagonal. Os valores antigos nunca são sobrescritos durante uma varredura.

## Convergência

A iteração converge quando o raio espectral da matriz de iteração é menor que um. A dominância diagonal estrita é uma condição suficiente.

Para verificar seu entendimento, separe a diagonal, varra as coordenadas e calcule o raio espectral.

Jacobi é a separação mais simples, e sua convergência é governada inteiramente por um raio espectral.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
