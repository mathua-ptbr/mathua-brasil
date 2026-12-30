# Subcategorias e subcategorias plenas

Uma subcategoria seleciona alguns objetos e alguns de seus morfismos, mantendo identidades e composição fechadas. Uma subcategoria plena mantém todos os morfismos entre os objetos escolhidos, de modo que é determinada inteiramente por uma escolha de objetos. Esta lição apresenta as condições de fechamento, conta subcategorias plenas de categorias finitas e registra como os morfismos são contados dentro delas.

## Definição e notação

Uma **subcategoria** $\mathcal{D}$ de uma categoria $\mathcal{C}$ consiste em uma coleção de objetos de $\mathcal{C}$ e, para cada par de objetos escolhidos, um subconjunto $\operatorname{Hom}_{\mathcal{D}}(x,y)\subseteq\operatorname{Hom}_{\mathcal{C}}(x,y)$ tal que toda identidade $1_x$ de um objeto escolhido pertence a $\operatorname{Hom}_{\mathcal{D}}(x,x)$ e o composto em $\mathcal{C}$ de dois morfismos em $\mathcal{D}$ também pertence a $\mathcal{D}$. A subcategoria é **plena** quando $\operatorname{Hom}_{\mathcal{D}}(x,y)=\operatorname{Hom}_{\mathcal{C}}(x,y)$ para todos os objetos escolhidos $x,y$.

## Subcategorias e fechamento sob composição

Uma subcategoria deve conter a identidade de cada um de seus objetos e deve ser fechada sob composição sempre que os compostos existirem na categoria ambiente. Tomar meramente um subconjunto dos objetos e um subconjunto das flechas não é suficiente. Para uma categoria discreta, cujos únicos morfismos são identidades, toda subcategoria determinada por um subconjunto de objetos é automaticamente plena e fechada, de modo que há $2^n$ subcategorias plenas sobre $n$ objetos.

## Subcategorias plenas sobre subconjuntos de objetos

Uma subcategoria plena é determinada por seu conjunto de objetos: uma vez escolhidos os objetos, todos os morfismos ambientes entre eles devem ser mantidos. Em uma categoria discreta com $n$ objetos, as subcategorias plenas com exatamente $r$ objetos estão em bijeção com os subconjuntos de $r$ elementos dos $n$ objetos e totalizam $\binom{n}{r}$. O número total sobre todos os $r$ é $2^n$ pelo teorema binomial.

## Contagem de morfismos em subcategorias plenas

Se uma categoria finita tem $n$ objetos, $k$ endomorfismos em cada objeto e $m$ morfismos entre cada par ordenado de objetos distintos, então uma subcategoria plena sobre $r$ objetos escolhidos mantém todos os morfismos entre eles. Os $r$ objetos contribuem com $r$ conjuntos de endomorfismos de tamanho $k$, dando $rk$ morfismos, e os $r(r-1)$ pares ordenados de objetos distintos escolhidos contribuem com $r(r-1)m$ morfismos. A subcategoria plena tem, portanto, $rk+r(r-1)m$ morfismos.

## Teorema e esboço de prova

**Proposição.** Uma subcategoria plena de uma categoria é determinada unicamente por seu conjunto de objetos e uma subcategoria plena de uma categoria discreta é simplesmente a categoria discreta sobre o subconjunto escolhido.

- Prova. Seja $\mathcal{D}$ uma subcategoria plena de $\mathcal{C}$ e seja $\operatorname{Ob}(\mathcal{D})=S$. Para quaisquer $x,y\in S$, a plenitude força $\operatorname{Hom}_{\mathcal{D}}(x,y)=\operatorname{Hom}_{\mathcal{C}}(x,y)$, de modo que todos os conjuntos de morfismos são fixados por $S$. Identidades e compostos já estão nesses conjuntos porque $\mathcal{C}$ é uma categoria. Quando $\mathcal{C}$ é discreta, todo conjunto hom entre objetos distintos é vazio e todo conjunto de endomorfismos é um singleton, de modo que os únicos morfismos sobre $S$ são as identidades e a subcategoria plena é a categoria discreta sobre $S$.

## Exemplo resolvido

Uma categoria discreta tem 5 objetos. O número de subcategorias plenas com exatamente 2 objetos é $\binom{5}{2}=10$ e o número total de subcategorias plenas é $2^5=32$. Agora, seja uma categoria finita com 4 objetos, 3 endomorfismos em cada objeto e 2 morfismos entre cada par ordenado de objetos distintos. Uma subcategoria plena sobre 2 objetos tem $2\cdot 3+2\cdot 1\cdot 2=10$ morfismos.

## Contraexemplo e erro comum

Considere a categoria $\mathbf{Set}$ e mantenha apenas os objetos com no máximo um elemento, mas conserve somente as aplicações identidade e omita a única aplicação do conjunto vazio para o singleton. Isto não é uma subcategoria, porque o composto da única aplicação do conjunto vazio para o conjunto vazio com qualquer coisa, ou a inclusão do conjunto vazio no singleton, exige a aplicação omitida. O fechamento sob composição e identidades faz parte da definição.

### Erro comum

Um equívoco comum é que qualquer escolha de objetos e qualquer escolha de morfismos entre eles forma uma subcategoria. Por exemplo, em uma categoria com dois objetos e uma única flecha não identidade $f$ que não é uma identidade, selecionar apenas $f$ e omitir a identidade de seu domínio viola o axioma da identidade. Uma subcategoria deve conter identidades e todos os compostos de seus morfismos selecionados.

## Conceitos relacionados

Esta lição baseia-se em categorias e composição. Ela conduz a categorias concretas, imersões plenas, esqueletos de categorias e à imersão de Yoneda em uma categoria de pré-feixes.
