# Categorias opostas

Toda categoria possui uma categoria oposta formal na qual todas as flechas são invertidas. A construção oposta transforma o raciocínio covariante em raciocínio contravariante e duplica toda propriedade universal com um enunciado dual. Esta aula define a categoria oposta, calcula suas contagens de morfismos e mostra como monomorfismos e epimorfismos trocam de papel sob dualidade.

## Definição e notação

Seja $\mathcal{C}$ uma categoria. A **categoria oposta** $\mathcal{C}^{\mathrm{op}}$ tem os mesmos objetos que $\mathcal{C}$ e, para objetos $x,y$, define-se $\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(x,y)=\operatorname{Hom}_{\mathcal{C}}(y,x)$. A composição é invertida: se $f\in\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(x,y)$ e $g\in\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(y,z)$, então $g\circ_{\mathrm{op}}f$ corresponde a $f\circ_{\mathcal{C}}g$. As identidades permanecem as mesmas.

## Dualidade e a categoria oposta

A categoria oposta preserva o número de morfismos. Uma categoria finita com $n$ objetos, $k$ endomorfismos por objeto e $m$ morfismos em cada hom-set entre objetos distintos tem $nk+n(n-1)m$ morfismos, e sua oposta tem a mesma contagem, pois a inversão é uma bijeção sobre as flechas e troca $\operatorname{Hom}(x,y)$ por $\operatorname{Hom}(y,x)$. Tomar a oposta duas vezes retorna a categoria original: $(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}}=\mathcal{C}$.

## Monomorfismos e epimorfismos se dualizam

Um morfismo $f$ é um monomorfismo em $\mathcal{C}^{\mathrm{op}}$ exatamente quando $f$ é um epimorfismo em $\mathcal{C}$, e vice-versa. Para $\mathbf{Set}^{\mathrm{op}}$, isso significa que um morfismo de um objeto $A$ para um objeto $B$, que é uma função $B\to A$ em $\mathbf{Set}$, é epi em $\mathbf{Set}^{\mathrm{op}}$ exatamente quando essa função $B\to A$ é injetora. Portanto, os epimorfismos de um objeto $A$ com $n$ elementos para um objeto $B$ com $m$ elementos em $\mathbf{Set}^{\mathrm{op}}$ correspondem em número às injeções de um conjunto com $m$ elementos em um conjunto com $n$ elementos.

## Composição na categoria oposta

Pares composáveis na categoria oposta correspondem bijetivamente a pares composáveis na categoria original, invertendo a ordem das duas flechas. Se uma categoria finita tem $n$ objetos e $k$ morfismos em cada hom-set entre objetos distintos, então um par composável de morfismos não identidade passando por três objetos distintos é determinado por uma tripla ordenada de objetos e duas escolhas de morfismo. A contagem $n(n-1)(n-2)k^2$ permanece, portanto, inalterada na categoria oposta.

## Teorema e esboço de prova

**Teorema.** Para quaisquer objetos $x,y$ em uma categoria, $f:x\to y$ é um isomorfismo em $\mathcal{C}$ se e somente se o morfismo correspondente $y\to x$ é um isomorfismo em $\mathcal{C}^{\mathrm{op}}$.

- Prova. Se $g\circ f=1_x$ e $f\circ g=1_y$ em $\mathcal{C}$, então em $\mathcal{C}^{\mathrm{op}}$ as flechas invertidas satisfazem $f\circ_{\mathrm{op}}g=1_y$ e $g\circ_{\mathrm{op}}f=1_x$, pois a composição é invertida. Assim, a flecha invertida é um isomorfismo. Aplicando o mesmo argumento a $\mathcal{C}^{\mathrm{op}}$, prova-se a recíproca, já que $(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}}=\mathcal{C}$.

## Exemplo resolvido

Em $\mathbf{Set}^{\mathrm{op}}$, tome um objeto $A$ com 4 elementos e um objeto $B$ com 2 elementos. Um epimorfismo de $A$ para $B$ em $\mathbf{Set}^{\mathrm{op}}$ é uma injeção do conjunto $B$ com 2 elementos no conjunto $A$ com 4 elementos. O número é $4\cdot 3=12$. Na oposta de uma categoria finita com 5 objetos e 2 morfismos em cada hom-set entre objetos distintos, um par composável sobre três objetos distintos pode ser escolhido de $5\cdot 4\cdot 3\cdot 2\cdot 2=240$ maneiras.

## Contraexemplo e erro comum

A oposta de uma categoria de poset é o poset com a ordem invertida. É um erro comum pensar que passar à categoria oposta altera os objetos ou adiciona novos morfismos. Em uma cadeia $1<2<3$, a cadeia oposta tem flechas $3\to2\to1$, mas os mesmos três objetos e os mesmos seis morfismos; apenas a direção de cada flecha não identidade muda.

### Erro comum

Os estudantes frequentemente tratam $\mathcal{C}^{\mathrm{op}}$ como se a composição fosse mantida na mesma ordem. Inverter as flechas também inverte a ordem da composição, então se $f:x\to y$ e $g:y\to z$ em $\mathcal{C}$, o composto em $\mathcal{C}^{\mathrm{op}}$ é o invertido $g\circ f$ indo de $z$ para $x$. Prestar atenção a essa ordem evita erros de sinal e de direção em argumentos de dualidade.

## Conceitos relacionados

Esta aula se baseia em categorias e composição. Ela conduz a funtores contravariantes, funtores hom, dualidade entre produtos e coprodutos e às noções duais de igualador e coigualador.
