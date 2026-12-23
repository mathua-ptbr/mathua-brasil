# O Princípio do Argumento

## Zeros e polos

O princípio do argumento relaciona a variação do argumento de uma função analítica ao longo de um contorno fechado com os zeros e polos no interior. Para uma função meromorfa no interior de um contorno fechado simples, sem zeros ou polos sobre o contorno, a variação do argumento dividida por dois pi é igual ao número de zeros menos o número de polos, contados com multiplicidade.

O enunciado é um artifício de contabilidade para o número de voltas. À medida que o contorno é percorrido, a curva imagem dá uma volta em torno da origem para cada zero e uma volta no sentido oposto para cada polo. O número total de voltas é a diferença. É por isso que o princípio também é chamado de princípio do argumento.

Para aplicá-lo, fatore a função nas proximidades de cada zero ou polo. Um zero de ordem m contribui com m, e um polo de ordem m contribui com menos m. O contorno deve evitar todos esses pontos, de modo que pequenos círculos em torno deles são excluídos se necessário. A variação do argumento é então calculada ao longo da curva restante.

## A contribuição do número de voltas

A variação do argumento é um número real, mas só está definida a menos de dois pi até que escolhamos um ramo contínuo ao longo do contorno. A variação total é um múltiplo inteiro de dois pi precisamente porque a curva imagem é fechada. Esse inteiro é o número de voltas da imagem em torno da origem.

Para uma função racional, o princípio do argumento fornece a diferença entre o número de zeros e o número de polos. Se a função é um polinômio, não há polos, então a variação do argumento conta os zeros. Essa é a maneira usual de contar raízes no interior de um contorno sem resolver a equação.

Calcular a variação diretamente costuma ser mais difícil do que contar zeros e polos. O princípio é mais útil na direção oposta: zeros e polos conhecidos preveem o número de voltas, que pode então ser usado para analisar estabilidade ou para provar que uma curva envolve a origem. Na teoria de controle, isso se torna o critério de Nyquist.

## Rouché como consequência

O teorema de Rouché compara duas funções analíticas sobre um contorno. Se uma função é estritamente maior que a outra sobre o contorno, então as duas funções têm o mesmo número de zeros no interior. A demonstração aplica o princípio do argumento à família que interpola entre elas e observa que o número de voltas não pode mudar sem um zero sobre o contorno.

A aplicação usual conta os zeros de um polinômio complicado comparando-o com seu termo dominante sobre um círculo grande. Por exemplo, um polinômio de grau n é dominado por seu termo líder sobre um círculo suficientemente grande, então ele tem n zeros contados com multiplicidade. Isso prova o teorema fundamental da álgebra sem resolver a equação.

Rouché também é útil para localizar zeros em uma região. Escolha uma função de comparação cujos zeros sejam conhecidos e verifique a desigualdade estrita na fronteira. A conclusão é local à região, então regiões diferentes podem ser tratadas separadamente. A desigualdade estrita é essencial; a igualdade sobre o contorno permite que a contagem mude.
