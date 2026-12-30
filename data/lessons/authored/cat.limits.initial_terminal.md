# Objetos inicial e terminal

Um objeto inicial tem exatamente um morfismo para cada objeto, enquanto um objeto terminal tem exatamente um morfismo vindo de cada objeto. Estes são o limite vazio e o colimite vazio e ancoram construções universais como produtos e coprodutos. Esta aula define objetos inicial e terminal, conta morfismos de e para eles e discute unicidade a menos de isomorfismo versus não unicidade efetiva.

## Definição e notação

Em uma categoria $\mathcal{C}$, um objeto 0 é **inicial** se, para todo objeto $x$, existe exatamente um morfismo $0\to x$. Um objeto 1 é **terminal** se, para todo objeto $x$, existe exatamente um morfismo $x\to 1$. Um objeto que é simultaneamente inicial e terminal é chamado de **objeto zero**. Objetos inicial e terminal são noções duais sob passagem à categoria oposta.

## Objetos inicial e terminal

Na categoria fina de uma ordem parcial produto sobre cadeias de $a$ e $b$ elementos, o elemento mínimo é inicial e o elemento máximo é terminal. Como a categoria é fina, existe exatamente um morfismo do objeto inicial para cada um dos $ab$ objetos, de modo que há $ab$ morfismos saindo do objeto inicial no total. Analogamente, há $ab$ morfismos entrando no objeto terminal no total.

## Morfismos saindo de um objeto inicial

A propriedade que define quantifica sobre todos os objetos: para cada objeto $x$, o conjunto de morfismos a partir do objeto inicial é um singleton. Em uma categoria fina, isso é automático para o elemento mínimo, pois a comparabilidade vale em uma direção e a finura limita o conjunto de morfismos a um elemento. Em uma categoria geral, a existência do morfismo único é uma propriedade universal genuína e não precisa decorrer da finura.

## Unicidade e não unicidade de objetos iniciais

Quaisquer dois objetos iniciais são isomorfos e o isomorfismo entre eles é único, mas uma categoria pode ter muitos objetos iniciais que são todos isomorfos entre si. A categoria indiscreta sobre $n$ objetos tem exatamente um morfismo entre cada par ordenado de objetos. Todo objeto tem um morfismo único para todo outro objeto, de modo que cada um dos $n$ objetos é inicial e também terminal.

## Teorema e esboço de prova

**Proposição.** Se 0 e $0'$ são ambos objetos iniciais, então existe um isomorfismo único $0\to0'$. Dualmente, quaisquer dois objetos terminais são unicamente isomorfos.

- Prova. Pela inicialidade de 0, existe um morfismo único $f:0\to0'$ e, pela inicialidade de $0'$, existe um morfismo único $g:0'\to0$. A composta $g\circ f:0\to0$ é um endomorfismo de 0. Pela inicialidade de 0, o único morfismo de 0 para si mesmo é a identidade $1_0$, logo $g\circ f=1_0$. De modo análogo, $f\circ g=1_{0'}$, de modo que $f$ e $g$ são isomorfismos inversos. A unicidade decorre do fato de que qualquer isomorfismo entre objetos iniciais é, em particular, um morfismo entre eles, e tal morfismo é único. O caso terminal é dual.

## Exemplo resolvido

No produto de uma cadeia de 3 elementos e uma cadeia de 4 elementos vistas como uma categoria fina, há $3\cdot4=12$ objetos. O elemento mínimo é inicial, com 12 morfismos saindo dele no total. O elemento máximo é terminal, com 12 morfismos entrando nele no total. Na categoria indiscreta sobre 5 objetos, todos os 5 objetos são iniciais e todos os 5 são terminais.

## Contraexemplo e erro comum

A categoria dos conjuntos tem o conjunto vazio como objeto inicial e qualquer singleton como objeto terminal. O conjunto vazio não é terminal porque, para um conjunto não vazio $X$, não existe função de $X$ para o conjunto vazio. Um singleton não é inicial porque não existe função de um singleton para o conjunto vazio; consequentemente, a categoria dos conjuntos não tem objeto zero.

### Erro comum

Um erro comum é supor que um objeto inicial deve ser único como objeto. Objetos iniciais são únicos apenas a menos de isomorfismo único; na categoria indiscreta sobre $n>1$ objetos, todos os objetos são iniciais. Além disso, a expressão "o objeto inicial" pode ocultar o fato de que a classe de isomorfismo única é o que é único.

## Conceitos relacionados

Esta aula se baseia em propriedades universais e categorias opostas. Ela conduz a produtos e coprodutos, objetos zero em categorias aditivas e o limite e o colimite vazios.
