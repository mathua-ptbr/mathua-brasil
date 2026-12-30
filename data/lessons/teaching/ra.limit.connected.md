# Conjuntos Conexos

**Conexo:** um conjunto que não pode ser escrito como a união de duas partes não vazias separadas uma da outra; na reta real, os conjuntos conexos são exatamente os intervalos.

## Separação e conexidade

Um conjunto é desconexo quando pode ser dividido em duas partes não vazias, cada uma disjunta da outra e nenhuma delas encontrando os pontos de acumulação da outra. A conexidade é a negação disso: não existe tal divisão. Na reta real, os conjuntos conexos são exatamente os intervalos, sejam limitados ou não e sejam abertos, fechados ou semiabertos. A definição é topológica e não métrica, de modo que sobrevive à passagem para espaços gerais, onde a conexidade é novamente a ausência de uma separação.

## Por que os intervalos são conexos

Suponha que um intervalo fosse dividido em duas partes não vazias separadas e tome um ponto de cada uma. O segmento entre eles está contido no intervalo, pois um intervalo contém tudo o que está entre dois quaisquer de seus pontos. Percorrendo esse segmento de um ponto escolhido até o outro, a pertinência teria de mudar, e o ponto em que ela muda não poderia ser atribuído a nenhuma das partes sem contradizer a separação. Essa é a ideia do valor intermediário em roupagem topológica, e é por isso que os subconjuntos conexos da reta são os intervalos.

## A continuidade preserva a conexidade

Uma função contínua leva um conjunto conexo a um conjunto conexo, pois uma separação da imagem se puxaria de volta, pela continuidade, a uma separação do domínio. Isso fornece uma prova elegante do teorema do valor intermediário: o intervalo é conexo, sua imagem por uma função contínua é conexa, logo é um intervalo, de modo que todo valor entre os valores dos extremos é atingido. O mesmo argumento mostra que uma função real contínua em um conjunto conexo tem imagem conexa, que é exatamente o que o teorema afirma.
