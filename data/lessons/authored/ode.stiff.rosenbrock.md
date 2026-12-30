# Métodos de Rosenbrock

Um método de Rosenbrock lineariza a equação implícita em torno do estado atual, de modo que cada passo precisa de um jacobiano e de uma sequência de resoluções lineares. Ele mantém a estabilidade de um método implícito sem uma iteração não linear.

## Linearização

O lado direito no novo instante é substituído por sua expansão de Taylor de primeira ordem em torno do estado atual. O novo valor desconhecido então aparece linearmente e pode ser isolado por meio de uma resolução matricial.

## Equações de estágio

Cada estágio resolve um sistema linear com a mesma matriz, deslocada por um coeficiente de estágio. Os lados direitos diferem, de modo que uma única fatoração serve para todos os estágios do passo.

## Custo e uso

O método precisa de uma avaliação do jacobiano e de uma fatoração por passo, em vez de uma iteração até a convergência. Isso o torna atraente para problemas rígidos de dimensão moderada, nos quais uma fatoração densa é viável.

Para verificar seu entendimento, expanda o lado direito, monte a matriz de estágio e conte os jacobianos.

Os métodos de Rosenbrock são o compromisso linear-implícito entre a robustez de um método totalmente implícito e o custo de um método explícito.
