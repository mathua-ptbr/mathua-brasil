# Equivalência de categorias

Uma equivalência de categorias identifica duas categorias que têm os mesmos objetos e morfismos a menos de isomorfismo coerente. Diferentemente de um isomorfismo de categorias, ela não exige funtores inversos estritos, apenas quasi-inversos com isomorfismos naturais. Esta aula define equivalências, relaciona-as a funtores plenamente fiéis e essencialmente sobrejetores, conta equivalências de categorias discretas e grupoides e estuda pares de quasi-inversos.

## Definição e notação

Uma **equivalência de categorias** é um funtor $F:\mathcal{C}\to\mathcal{D}$ para o qual existe um funtor $G:\mathcal{D}\to\mathcal{C}$ e isomorfismos naturais $\eta:1_{\mathcal{C}}\Rightarrow G\circ F$ e $\varepsilon:F\circ G\Rightarrow 1_{\mathcal{D}}$. O funtor $G$ é um **quasi-inverso** de $F$. Uma equivalência é mais estrita do que um isomorfismo de categorias porque $GF$ e $FG$ precisam apenas ser naturalmente isomorfos às identidades, não iguais.

## Equivalência de categorias como plenamente fiel e essencialmente sobrejetora

Um funtor é uma equivalência se e somente se é plenamente fiel e essencialmente sobrejetor. Para categorias discretas, um funtor é plenamente fiel exatamente quando é injetor sobre os objetos e essencialmente sobrejetor exatamente quando é sobrejetor sobre os objetos. Portanto, uma equivalência entre categorias discretas é exatamente uma bijeção sobre os objetos, de modo que ela existe apenas quando os números de objetos coincidem e, nesse caso, há $n!$ equivalências.

## Quasi-inversos e unidade counidade

Dada uma equivalência $F$ entre categorias discretas sobre $n$ objetos e $n$ objetos, um quasi-inverso $G$ deve ser um funtor cujo composto com $F$ é naturalmente isomorfo à identidade. Como as categorias são discretas, os isomorfismos naturais são identidades, logo $G\circ F=1$ e $F\circ G=1$ estritamente. Assim, $G$ é a bijeção inversa de $F$. Cada uma das $n!$ bijeções produz exatamente um par ordenado $(F,G)$, de modo que há $n!$ pares de quasi-inversos.

## Equivalências de grupoides e esqueletos

Um esqueleto de um grupoide tem um objeto por componente conexa e grupo de automorfismos igual ao grupo de automorfismos de qualquer objeto naquela componente. Se um grupoide tem $c$ componentes conexas e cada componente tem um esqueleto de um único objeto com $k$ automorfismos, o esqueleto tem $c$ objetos e nenhum morfismo entre objetos distintos, logo tem $ck$ morfismos no total. O grupoide original é equivalente a esse esqueleto.

## Teorema e esboço de prova

**Proposição.** A equivalência de categorias é uma relação de equivalência sobre categorias pequenas e um funtor é uma equivalência exatamente quando é plenamente fiel e essencialmente sobrejetor.

- Prova. A reflexividade é testemunhada pelo funtor identidade e pelas transformações naturais identidade. A simetria segue invertendo os papéis de $F$ e de seu quasi-inverso $G$, e a transitividade segue compondo quasi-inversos em ordem inversa e compondo os isomorfismos naturais. Para a caracterização, uma equivalência fornece bijeções sobre os conjuntos de hom-morfismos por meio da conjugação com os isomorfismos naturais, provando a plenitude e a fidelidade, e a sobrejetividade essencial segue porque todo objeto é isomorfo à sua imagem sob $F\circ G$. A recíproca constrói um quasi-inverso escolhendo para cada objeto do contradomínio uma imagem isomorfa e usando a plenitude e a fidelidade para defini-lo sobre os morfismos.

## Exemplo resolvido

Para categorias discretas sobre 3 objetos, há $3!=6$ equivalências da categoria nela mesma e 6 pares de quasi-inversos. Entre categorias discretas sobre 3 e 4 objetos há 0 equivalências. Um grupoide com 3 componentes conexas e 2 automorfismos por objeto em cada componente tem um esqueleto com 3 objetos e $3\cdot2=6$ morfismos.

## Contraexemplo e erro comum

Um funtor entre categorias discretas que é apenas sobrejetor sobre os objetos não precisa ser uma equivalência: uma aplicação de um conjunto de 4 elementos sobre um conjunto de 2 elementos não é injetora, logo não é plenamente fiel. Reciprocamente, um funtor que é injetor sobre os objetos mas deixa de fora um objeto não é essencialmente sobrejetor. Ambas as condições são necessárias.

### Erro comum

Um erro comum é supor que uma equivalência de categorias exige um isomorfismo de categorias com funtores inversos estritos. Muitas equivalências naturais não são isomorfismos estritos. Por exemplo, a categoria dos espaços vetoriais de dimensão finita sobre um corpo é equivalente à sua oposta por meio do funtor espaço dual, testemunhada pelos isomorfismos naturais $X\cong X^{**}$ e $V\cong V^{**}$; esses não são funtores identidade, mas ainda assim fornecem uma equivalência de categorias.

## Conceitos relacionados

Esta aula se apoia em funtores plenamente fiéis e essencialmente sobrejetores. Ela conduz a esqueletos, equivalências adjuntas e à visão categórica de classificar objetos a menos de equivalência.
