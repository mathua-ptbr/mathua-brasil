# Funtores adjuntos

Uma adjunção consiste em funtores $F:\mathcal{C}\to\mathcal{D}$ e $G:\mathcal{D}\to\mathcal{C}$ juntamente com uma bijeção natural entre conjuntos de morfismos ou, equivalentemente, transformações unidade e counidade. As adjunções são onipresentes em álgebra e topologia, transformando construções livres em adjuntos à esquerda e funtores esquecidos em adjuntos à direita. Esta aula define adjunções, trabalha com a adjunção produto-exponencial em conjuntos e conta adjunções entre categorias discretas.

## Definição e notação

Os funtores $F:\mathcal{C}\to\mathcal{D}$ e $G:\mathcal{D}\to\mathcal{C}$ formam uma **adjunção** $F\dashv G$ quando existe uma bijeção natural $$\operatorname{Hom}_{\mathcal{D}}(F(x),y)\cong\operatorname{Hom}_{\mathcal{C}}(x,G(y))$$ para todos os objetos $x,y$. O funtor $F$ é o **adjunto à esquerda** e $G$ é o **adjunto à direita**. A bijeção é natural em $x$ e $y$ em relação aos morfismos nas duas categorias.

## Definição e caracterização de adjunções por conjuntos de morfismos

Uma adjunção pode ser enunciada por uma bijeção de conjuntos de morfismos natural em ambos os argumentos. Na categoria dos conjuntos finitos, se $F(A)$ tem $n$ elementos e $Y$ tem $m$ elementos, então $\operatorname{Hom}(F(A),Y)$ tem $m^n$ elementos: uma função de um conjunto de $n$ elementos para um conjunto de $m$ elementos. A bijeção da adjunção diz que o mesmo conjunto tem a cardinalidade de $\operatorname{Hom}(A,G(Y))$, o que restringe $G(Y)$ a ter tamanho compatível com essa fórmula.

## Adjunção produto-exponencial em conjuntos

O funtor $F(X)=A\times X$ é adjunto à esquerda do funtor $G(Y)=Y^A$ das funções de $A$ para $Y$. A bijeção envia uma função $f:A\times X\to Y$ para a função currificada $\widetilde{f}:X\to Y^A$ dada por $\widetilde{f}(x)(a)=f(a,x)$. Se $A$ tem $a$ elementos, $X$ tem $x$ elementos e $Y$ tem $y$ elementos, então $Y^A$ tem $y^a$ elementos e o número de morfismos $X\to Y^A$ é $(y^a)^x=y^{ax}$.

## Adjunções entre categorias discretas

Sejam $D_n$ e $D_m$ categorias discretas sobre $n$ e $m$ objetos. Um funtor $F:D_n\to D_m$ tem adjunto à direita exatamente quando $F$ é uma bijeção sobre os objetos. De fato, em uma categoria discreta cada conjunto de morfismos é vazio ou um singleton, então as bijeções da adjunção forçam $F(x)=y$ se e somente se $x=G(y)$, tornando $G$ inverso de $F$. Assim, funtores adjuntos existem apenas quando $n=m$ e há $n!$ funtores com adjunto à direita.

## Teorema e esboço de prova

**Teorema.** Um funtor $F:\mathcal{C}\to\mathcal{D}$ tem adjunto à direita se e somente se, para todo $y\in\mathcal{D}$, o funtor $\operatorname{Hom}_{\mathcal{D}}(F(-),y)$ é representável e, então, os objetos representantes podem ser escolhidos para definir $G$.

- Prova. Observe que $\operatorname{Hom}_{\mathcal{D}}(F(-),y)$ é um funtor contravariante sobre $\mathcal{C}$. Se $F\dashv G$, então, pela bijeção da adjunção, ele é naturalmente isomorfo a $\operatorname{Hom}_{\mathcal{C}}(-,G(y))$, que é representável por $G(y)$. Reciprocamente, se cada $\operatorname{Hom}(F(-),y)$ é representado por algum objeto $G(y)$, as escolhas são únicas a menos de isomorfismo pelo lema de Yoneda e se organizam em um funtor $G$ sobre os morfismos usando a naturalidade; os isomorfismos representantes então fornecem as bijeções da adjunção naturais em ambas as variáveis.

## Exemplo resolvido

Em $\mathbf{Set}$, sejam $A$ com 2 elementos, $X$ com 3 elementos e $Y$ com 4 elementos. O conjunto $Y^A$ tem $4^2=16$ funções de $A$ para $Y$ e o número de morfismos $X\to Y^A$ é $16^3=4096=4^{2\cdot3}$. Do outro lado, $A\times X$ tem $2\cdot3=6$ elementos e há $4^6=4096$ funções $A\times X\to Y$, o que coincide com a adjunção. Entre categorias discretas sobre 3 objetos, há $3!=6$ funtores com adjunto à direita.

## Contraexemplo e erro comum

A inclusão de uma subcategoria não plena não tem automaticamente adjunto à direita ou à esquerda. Por exemplo, o funtor esquecido da categoria dos corpos e homomorfismos de anéis para a categoria dos anéis não tem adjunto à esquerda: não existe corpo livre sobre o anel nulo ou sobre um anel com divisores de zero que possa receber um único homomorfismo de anéis desse anel em todo corpo. A existência de adjuntos é uma condição forte, não uma consequência formal de ser um funtor esquecido.

### Erro comum

Um erro comum é escrever a bijeção da adjunção com os funtores invertidos, $\operatorname{Hom}(G(y),x)\cong\operatorname{Hom}(y,F(x))$. O adjunto à esquerda aparece à esquerda do conjunto de morfismos de origem e o adjunto à direita à direita do conjunto de morfismos de destino na fórmula padrão $\operatorname{Hom}(F(x),y)\cong\operatorname{Hom}(x,G(y))$. Inverter os papéis muda qual funtor é o adjunto à esquerda e geralmente produz uma afirmação falsa.

## Conceitos relacionados

Esta aula se baseia em funtores e elementos universais. Ela conduz à unidade e à counidade, à definição por conjuntos de morfismos, às adjunções livres-esquecidas, à preservação de limites por adjuntos à direita e às extensões de Kan.
