# Sobrerrelaxação Sucessiva

## Relaxação

A sobrerrelaxação sucessiva atualiza cada componente usando uma combinação ponderada do valor antigo e do valor de Gauss-Seidel. O peso é chamado de parâmetro de relaxação e costuma ser escrito como ômega.

Quando ômega é igual a um, o método é exatamente o de Gauss-Seidel. Valores acima de um extrapolam na direção da atualização, enquanto valores abaixo de um amorteecem o passo.

O objetivo da extrapolação é a velocidade. Um ômega bem escolhido pode reduzir substancialmente o número de iterações, especialmente para os grandes sistemas esparsos que surgem de equações diferenciais discretizadas.

## Escolha de Ômega

Para uma matriz tridiagonal existe uma fórmula clássica para o parâmetro ótimo. Ela depende apenas do raio espectral da matriz de iteração de Jacobi.

A fórmula fornece um valor entre um e dois quando o raio de Jacobi é menor que um. À medida que o raio se aproxima de um, o ômega ótimo se aproxima de dois e o ganho em relação a Gauss-Seidel aumenta.

Na prática, o raio espectral não é conhecido exatamente. Ele é estimado durante a iteração, ou um pequeno conjunto de valores candidatos é testado e o mais rápido é mantido.

## Convergência

O método converge para matrizes simétricas positivas definidas sempre que ômega está estritamente entre zero e dois. Fora desse intervalo, a iteração geralmente diverge, mesmo para problemas muito bem condicionados.

A taxa de convergência é governada pelo raio espectral da matriz de iteração. Minimizar esse raio é exatamente o que o parâmetro ótimo faz.

A sobrerrelaxação é barata de adicionar a um código de Gauss-Seidel existente. Ela não exige armazenamento extra de matriz e requer apenas algumas multiplicações adicionais por componente.
