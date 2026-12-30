# Funtores fiéis

Um funtor fiel não funde morfismos paralelos distintos: ele aplica cada hom-conjunto injetivamente no hom-conjunto correspondente do contradomínio. A fidelidade é uma das metades da condição para um funtor plenamente fiel e é a propriedade dos funtores esquecidos em categorias concretas. Esta lição define fidelidade, conta funtores fiéis entre categorias finas e discretas e mostra por que funtores com valores em categorias finas são automaticamente fiéis.

## Definição e notação

Um funtor $F:\mathcal{C}\to\mathcal{D}$ é **fiel** quando, para todo par de objetos $x,y$, a aplicação induzida $F_{x,y}:\operatorname{Hom}_{\mathcal{C}}(x,y)\to\operatorname{Hom}_{\mathcal{D}}(F(x),F(y))$ é injetora. Ele é **pleno** quando toda aplicação desse tipo é sobrejetora. Um funtor que é simultaneamente fiel e pleno é **plenamente fiel**.

## Fidelidade como injetividade nos hom-conjuntos

A fidelidade é uma condição sobre cada hom-conjunto separadamente. Se a categoria de origem é discreta, todo hom-conjunto tem no máximo o morfismo identidade, de modo que todo funtor com origem em uma categoria discreta é automaticamente fiel. O número de funtores da categoria discreta sobre $n$ objetos para a categoria discreta sobre $m$ objetos é, portanto, simplesmente $m^n$.

## Funtores fiéis entre categorias finas

Se a categoria de origem é fina, todo hom-conjunto tem no máximo um elemento, de modo que a aplicação induzida em qualquer hom-conjunto é automaticamente injetora. Logo, todo funtor entre categorias finas é fiel. Em particular, os funtores fiéis de uma cadeia de $m$ elementos para uma cadeia de $n$ elementos são precisamente as aplicações que preservam a ordem, das quais há $\binom{m+n-1}{m}$.

## Funtores constantes de uma cadeia para uma categoria discreta

Um funtor de uma cadeia com $m\ge2$ objetos para uma categoria discreta sobre $n$ objetos deve enviar todo objeto ao mesmo objeto do contradomínio, pois qualquer morfismo não identidade $x\to y$ teria, caso contrário, de ser aplicado em um morfismo entre objetos distintos em uma categoria discreta, onde nenhum existe. Assim, há $n$ funtores constantes. Cada um é fiel porque cada hom-conjunto de origem tem no máximo um elemento e é aplicado em um hom-conjunto identidade unitário, de modo que a injetividade nos hom-conjuntos vale.

## Teorema e esboço de prova

**Proposição.** A composição de dois funtores fiéis é fiel e um funtor fiel reflete a igualdade de morfismos paralelos.

- Prova. Sejam $F:\mathcal{C}\to\mathcal{D}$ e $G:\mathcal{D}\to\mathcal{E}$ fiéis. Para morfismos $f,g:x\to y$ com $(G\circ F)(f)=(G\circ F)(g)$, a fidelidade de $G$ dá $F(f)=F(g)$ e a fidelidade de $F$ dá $f=g$. Assim, $G\circ F$ é fiel. A segunda afirmação é apenas a contrapositiva da injetividade: se $F(f)=F(g)$ para $f,g$ paralelos, então $f=g$; equivalentemente, se $f\ne g$, então $F(f)\ne F(g)$.

## Exemplo resolvido

Um funtor da categoria discreta sobre 3 objetos para a categoria discreta sobre 5 objetos tem $5^3=125$ escolhas e todas são fiéis. O número de funtores fiéis de uma cadeia de 3 elementos para uma cadeia de 5 elementos é $\binom{3+5-1}{3}=\binom{7}{3}=35$. O número de funtores de uma cadeia de 4 objetos para uma categoria discreta sobre 6 objetos é 6, a saber, os funtores constantes, e todos os 6 são fiéis.

## Contraexemplo e erro comum

O funtor esquecido da categoria dos grupos para a categoria dos conjuntos é fiel porque um homomorfismo de grupos é determinado pela sua função subjacente. O funtor esquecido da categoria dos espaços topológicos para a categoria dos conjuntos também é fiel, ainda que uma aplicação contínua possa não ser injetora nem sobrejetora. A fidelidade de um funtor não afirma que ele é injetor sobre objetos nem que reflete isomorfismos.

### Erro comum

Um erro comum é confundir fidelidade com injetividade sobre objetos. Um funtor fiel pode enviar objetos distintos ao mesmo objeto do contradomínio. Por exemplo, um funtor de uma categoria discreta com dois objetos para uma categoria com um objeto envia ambos os objetos ao único objeto e ainda é fiel, porque os únicos hom-conjuntos são unitários e são aplicados no hom-conjunto identidade unitário.

## Conceitos relacionados

Esta lição se apoia em funtores covariantes. Ela conduz a funtores plenos, imersões plenamente fiéis, equivalências de categorias e ao mergulho de Yoneda, que é plenamente fiel.
