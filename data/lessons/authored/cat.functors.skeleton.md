# Esqueletos de categorias

Um esqueleto de uma categoria escolhe um objeto de cada classe de isomorfismo e mantém todos os morfismos entre os objetos escolhidos. É um modelo estrito pequeno da categoria a menos de equivalência, e toda categoria é equivalente a qualquer um de seus esqueletos. Esta aula define esqueletos, calcula seus objetos e morfismos para categorias discretas, grupoides e categorias finas e prova a unicidade a menos de isomorfismo.

## Definição e notação

Um **esqueleto** de uma categoria $\mathcal{C}$ é uma subcategoria plena $\mathcal{S}$ contendo exatamente um objeto de cada classe de isomorfismo de $\mathcal{C}$. Equivalentemente, todo objeto de $\mathcal{C}$ é isomorfo a um objeto de $\mathcal{S}$ e dois objetos distintos quaisquer de $\mathcal{S}$ não são isomorfos. As duas formulações são equivalentes a menos de substituir objetos por cópias isomorfas.

## Esqueletos e classes de isomorfismo

Um esqueleto tem exatamente um objeto para cada classe de isomorfismo da categoria original. Se uma categoria finita tem $n$ objetos particionados em classes de isomorfismo de tamanho $k$ cada, então há $n/k$ classes de isomorfismo e o esqueleto tem $n/k$ objetos. Em particular, um esqueleto de uma categoria discreta com $n$ objetos tem $n$ objetos. De modo mais geral, a inclusão de um esqueleto na categoria original é uma equivalência de categorias.

## Esqueletos de grupoides

Em um grupoide todo morfismo é um isomorfismo, então as classes de isomorfismo de objetos são as componentes conexas. Um esqueleto de um grupoide com $c$ componentes conexas e $k$ automorfismos em cada objeto tem $c$ objetos, um por componente, e cada objeto tem $k$ automorfismos. Não há morfismos entre objetos distintos do esqueleto porque objetos em componentes diferentes não são isomorfos. Portanto o esqueleto tem $ck$ morfismos no total.

## Esqueletos de categorias finas

Uma categoria fina proveniente de uma ordem parcial não tem objetos distintos isomorfos: se $x\le y$ e $y\le x$, então a antissimetria dá $x=y$. Portanto toda categoria de poset é igual ao seu próprio esqueleto. Para um produto de cadeias de $a$ e $b$ elementos, a comparabilidade é coordenada a coordenada e o número de morfismos nesse esqueleto é $\frac{a(a+1)}{2}\cdot\frac{b(b+1)}{2}$.

## Teorema e esboço de prova

**Proposição.** Toda categoria é equivalente a qualquer esqueleto, e dois esqueletos quaisquer da mesma categoria são isomorfos.

- Prova. Seja $\mathcal{S}$ um esqueleto de $\mathcal{C}$ com funtor de inclusão $i:\mathcal{S}\to\mathcal{C}$. Por construção, todo objeto de $\mathcal{C}$ é isomorfo a um objeto de $\mathcal{S}$, logo $i$ é essencialmente sobrejetor. Como $\mathcal{S}$ é uma subcategoria plena, $i$ é pleno e fiel: cada conjunto de morfismos de $\mathcal{S}$ é exatamente o conjunto de morfismos correspondente de $\mathcal{C}$. Portanto $i$ é uma equivalência. Se $\mathcal{S}'$ é outro esqueleto, escolher para cada $s\in\mathcal{S}$ o único $s'\in\mathcal{S}'$ isomorfo a ele e escolher um isomorfismo dá um funtor inverso à comparação em ambas as direções a menos de isomorfismo natural, e a plenitude faz com que o funtor no nível dos esqueletos seja um isomorfismo de categorias.

## Exemplo resolvido

Uma categoria finita tem 12 objetos em classes de isomorfismo de tamanho 3 cada, então tem $12/3=4$ classes e um esqueleto com 4 objetos. Um grupoide com 3 componentes conexas e 4 automorfismos em cada objeto tem um esqueleto com 3 objetos e $3\cdot4=12$ morfismos. A categoria fina do produto de uma cadeia de 3 elementos e uma cadeia de 4 elementos tem $6\cdot10=60$ morfismos e é seu próprio esqueleto.

## Contraexemplo e erro comum

Uma categoria pode conter dois objetos distintos isomorfos, então ela não precisa ser igual ao seu esqueleto. A categoria com dois objetos $x,y$ e um isomorfismo entre eles tem um esqueleto com um objeto e grupo de automorfismos isomorfo ao grupo de automorfismos original. Dizer que uma categoria é igual ao seu esqueleto colapsaria erroneamente esses objetos isomorfos na categoria original.

### Erro comum

Um erro comum é tratar um esqueleto como dado de forma canônica. Dois esqueletos quaisquer da mesma categoria são isomorfos, mas o isomorfismo não é canônico porque depende de escolhas de isomorfismos entre representantes. A equivalência entre uma categoria e seu esqueleto é canônica apenas a menos de isomorfismo natural, não como funtor estrito.

## Conceitos relacionados

Esta aula se baseia na equivalência de categorias. Ela leva aos espaços classificantes de grupoides, à teoria dos cardinais como esqueletos de conjuntos e ao mergulho de Yoneda em categorias de pré-feixes.
