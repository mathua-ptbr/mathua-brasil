# Convergência de Métodos Iterativos

## Matrizes de Iteração

Uma iteração estacionária reescreve o sistema como x_new = T x_old + c. A matriz T é a matriz de iteração, e suas potências determinam como o erro muda de passo para passo.

O erro após k passos é T^k vezes o erro inicial. A convergência, portanto, depende de quão rapidamente as potências de T diminuem, e não do tamanho do lado direito.

Jacobi e Gauss-Seidel se encaixam nesse padrão. Suas matrizes de iteração diferem, e é por isso que um pode convergir enquanto o outro diverge no mesmo sistema.

## Raio Espectral

O raio espectral é o maior autovalor em valor absoluto da matriz de iteração. A iteração converge para todo vetor inicial exatamente quando o raio espectral é estritamente menor que um.

Um raio abaixo de um produz decaimento geométrico, com o erro multiplicado por aproximadamente o raio a cada passo. Um raio acima de um amplifica o erro até que a computação estoure ou perca toda a precisão.

O número de iterações necessárias para uma dada tolerância cresce como o logaritmo da tolerância dividido pelo logaritmo do raio. Pequenas melhorias no raio podem, portanto, produzir grandes economias.

## Testes Práticos

A dominância diagonal é uma condição suficiente conveniente. Se toda linha tem uma entrada diagonal maior que a soma dos módulos das entradas fora da diagonal, tanto Jacobi quanto Gauss-Seidel convergem.

Para matrizes simétricas positivas definidas, Gauss-Seidel converge mesmo sem dominância diagonal. Jacobi pode falhar, então a estrutura da matriz importa.

Quando nenhum teorema se aplica, o raio espectral pode ser estimado numericamente ou observado durante uma execução de teste. Um raio próximo de um alerta que a convergência será lenta.
