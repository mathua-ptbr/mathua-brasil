# Um passo do gradiente descendente

O gradiente descendente move um ponto contra o gradiente por uma quantidade chamada de tamanho do passo. A regra é uma linha, mas tudo o que importa está no tamanho e no que a próxima iteração faz com o objetivo. Um passo é fácil de calcular e fácil de verificar, o que o torna uma boa unidade para aprender a mecânica.

## Dando um passo

Calcule o gradiente no ponto atual, multiplique-o pelo tamanho do passo e subtraia. O resultado é o próximo ponto. Manter os valores intermediários visíveis importa, porque um deslize aritmético no gradiente se propaga para um passo que ainda parece plausível. O novo valor do objetivo deve ser menor, e compará-lo com o antigo é a verificação de sanidade mais barata.

## Prevendo a próxima iteração

Aplicar a regra duas vezes dá a segunda iteração, e o padrão pode ser previsto para uma função quadrática sem recalcular toda a sequência. Para uma quadrática unidimensional, o erro é multiplicado por um fator fixo a cada passo, de modo que a iteração é uma progressão geométrica. Prevê-la testa tanto o gradiente quanto o tamanho do passo ao mesmo tempo.

## Comparando duas direções

Duas direções candidatas podem ser comparadas pelo seu produto escalar com o gradiente, ou pelo objetivo após um passo de teste do mesmo comprimento. A direção com o produto escalar mais negativo faz mais progresso por unidade de deslocamento, em primeira ordem. Essa comparação é a intuição por trás da escolha de um pré-condicionador ou de uma direção de descida melhor.

Um único passo expõe todo o laço em miniatura: gradiente, escalonamento, atualização, verificação. Métodos que parecem complicados costumam ser este passo com uma escolha diferente de direção ou de tamanho.
