# Isomorfismos naturais

Um isomorfismo natural é uma transformação natural cuja cada componente é um isomorfismo. Ele identifica dois funtores como iguais a menos de uma reetiquetagem coerente e é a noção de igualdade usada na teoria das categorias. Esta lição caracteriza os isomorfismos naturais, conta-os em categorias discretas e categorias finas e mostra como Yoneda calcula isomorfismos naturais entre funtores representáveis.

## Definição e notação

Uma transformação natural $\alpha:F\Rightarrow G$ é um **isomorfismo natural** se existe uma transformação natural $\beta:G\Rightarrow F$ com $\beta\circ\alpha=1_F$ e $\alpha\circ\beta=1_G$. Equivalentemente, cada componente $\alpha_x:F(x)\to G(x)$ é um isomorfismo na categoria de chegada; os inversos então satisfazem automaticamente a naturalidade.

## Isomorfismos naturais têm componentes invertíveis

Uma transformação natural é um isomorfismo natural exatamente quando cada componente é um isomorfismo. Para ver isso, se $\alpha$ tem um inverso natural $\beta$, então $\beta_x\circ\alpha_x=1_{F(x)}$ e $\alpha_x\circ\beta_x=1_{G(x)}$, logo todo $\alpha_x$ é invertível. Reciprocamente, se todo $\alpha_x$ é invertível, defina $\beta_x=\alpha_x^{-1}$; o quadrado de naturalidade de $\alpha$ se rearranja no quadrado de naturalidade de $\beta$. Em uma categoria discreta com $n$ objetos, em que ambos os funtores associam um conjunto de $a$ elementos a cada objeto, um isomorfismo natural é uma família independente de $n$ bijeções, o que dá $(a!)^n$ isomorfismos naturais.

## Isomorfismos naturais em categorias finas

Em uma categoria fina os únicos isomorfismos são as identidades, porque um par de inversos $f:x\to y$ e $g:y\to x$ força $x=y$ em um poset antissimétrico. Assim, para funtores $F,G$ de uma categoria discreta com $n$ objetos para uma corrente com $m$ elementos, um isomorfismo $\alpha_x:F(x)\to G(x)$ força $F(x)=G(x)$ em cada objeto. Um par $(F,G)$ é naturalmente isomorfo exatamente quando $F=G$, e cada tal par dá um único isomorfismo natural. Há $m^n$ tais pares.

## Isomorfismos naturais de funtores representáveis

Pelo lema de Yoneda, as transformações naturais $\operatorname{Hom}(A,-)\Rightarrow\operatorname{Hom}(B,-)$ entre funtores representáveis covariantes em conjuntos correspondem a funções $B\to A$. Tal transformação é um isomorfismo natural exatamente quando a função correspondente é uma bijeção. Portanto, em $\mathbf{Set}$, isomorfismos naturais de $\operatorname{Hom}(A,-)$ para $\operatorname{Hom}(B,-)$ existem apenas quando $|A|=|B|$, e há $n!$ deles quando ambos os conjuntos têm tamanho $n$.

## Teorema e esboço de prova

**Teorema.** Uma transformação natural é um isomorfismo natural se e somente se todas as suas componentes são isomorfismos.

- Prova. Seja $\alpha:F\Rightarrow G$ uma transformação natural. Se $\alpha$ tem um inverso natural $\beta$, avaliar as equações de inverso em cada objeto $x$ dá $\beta_x\circ\alpha_x=1_{F(x)}$ e $\alpha_x\circ\beta_x=1_{G(x)}$, logo cada componente é um isomorfismo. Reciprocamente, suponha que cada $\alpha_x$ tenha um inverso $\beta_x$. Para um morfismo $f:x\to y$, parta de $G(f)\circ\alpha_x=\alpha_y\circ F(f)$. Componha à esquerda com $\beta_y$ e à direita com $\beta_x$ para obter $\beta_y\circ G(f)=\beta_y\circ\alpha_y\circ F(f)\circ\beta_x=F(f)\circ\beta_x$, que é o quadrado de naturalidade de $\beta$. Os inversos componente a componente, portanto, se reúnem em uma transformação natural inversa de $\alpha$.

## Exemplo resolvido

Na categoria discreta com 2 objetos, dois funtores que associam um conjunto de 3 elementos a cada objeto têm $(3!)^2=6^2=36$ isomorfismos naturais. Dois funtores de uma categoria discreta com 3 objetos para uma corrente com 4 elementos são naturalmente isomorfos apenas quando coincidem em todos os pontos, logo há $4^3=64$ pares ordenados naturalmente isomorfos. Em conjuntos finitos, o número de isomorfismos naturais de $\operatorname{Hom}(A,-)$ para $\operatorname{Hom}(B,-)$ é $4!=24$ quando $|A|=|B|=4$ e é 0 quando os tamanhos diferem.

## Contraexemplo e erro comum

Uma transformação natural cujas componentes são apenas injetoras ou apenas sobrejetoras não precisa ser um isomorfismo natural. Por exemplo, na categoria dos espaços vetoriais de dimensão finita, a transformação natural do funtor identidade para o funtor do duplo dual é um isomorfismo natural, enquanto a aplicação natural de um espaço vetorial para o seu dual exige uma escolha de base e não é natural.

### Erro comum

Um erro comum é pensar que dois funtores isomorfos devem ter o mesmo valor em cada objeto. Um isomorfismo natural permite uma família coerente de isomorfismos entre os valores, não igualdade. Por exemplo, em conjuntos finitos, seja $F(X)=X\times\{0\}$ e seja $G(X)=X$. As componentes $F(X)\to G(X)$ dadas por $(x,0)\mapsto x$ são isomorfismos naturais porque toda função $f:X\to Y$ satisfaz $f(x)=f(x)$. Os funtores têm valores diferentes como conjuntos em cada objeto, mas são naturalmente isomorfos.

Uma segunda concepção equivocada é substituir a naturalidade apenas pela invertibilidade componente a componente. A naturalidade é o que faz as componentes invertidas se colarem em um isomorfismo natural. Uma família de bijeções que não comuta com a ação dos morfismos não define uma transformação natural, ainda que cada componente individual seja invertível.

## Conceitos relacionados

Esta lição se apoia nas transformações naturais. Ela leva às categorias de funtores, à equivalência de categorias, ao lema de Yoneda e à noção de funtores representáveis serem únicos a menos de isomorfismo natural.
