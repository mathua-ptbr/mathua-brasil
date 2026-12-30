# Funtores plenos

Um funtor pleno é sobrejetivo em cada hom-conjunto: todo morfismo entre as imagens de dois objetos provém de um morfismo na fonte. Juntamente com a fidelidade, a plenitude caracteriza imersões de categorias a menos de equivalência. Esta lição define plenitude, conta funtores plenos entre cadeias e categorias discretas e distingue plenitude de sobrejetividade essencial.

## Definição e notação

Um funtor $F:\mathcal{C}\to\mathcal{D}$ é **pleno** quando, para todo par de objetos $x,y$, a aplicação $F_{x,y}:\operatorname{Hom}(x,y)\to\operatorname{Hom}(F(x),F(y))$ é sobrejetiva. Ele é **plenamente fiel** quando toda $F_{x,y}$ é bijetiva. A plenitude não exige que $F$ seja injetivo sobre objetos ou sobre morfismos; exige apenas que morfismos do alvo entre imagens se levantem a morfismos da fonte.

## Plenitude como sobrejetividade em hom-conjuntos

Em uma categoria fina, todo hom-conjunto tem no máximo um morfismo, de modo que um funtor entre categorias finas é pleno exatamente quando a aplicação que preserva ordem induzida não pula nenhuma comparabilidade: sempre que $F(x)\le F(y)$ no alvo, deve existir um morfismo $x\to y$ na fonte. Quando a fonte e o alvo são cadeias, isso faz de um funtor pleno uma aplicação monótona sobrejetiva. O número de aplicações monótonas sobrejetivas de uma cadeia de $m$ elementos sobre uma cadeia de $n$ elementos é $\binom{m-1}{n-1}$.

## Funtores plenamente fiéis entre cadeias

Um funtor entre categorias finas é plenamente fiel exatamente quando reflete ordem: $F(x)\le F(y)$ implica $x\le y$. Em cadeias, isso força a aplicação a ser estritamente crescente, logo injetiva sobre objetos. Uma aplicação estritamente crescente de uma cadeia de $m$ elementos em uma cadeia de $n$ elementos é determinada pela escolha de $m$ dos $n$ elementos do alvo, de modo que o número é $\binom{n}{m}$ quando $n\ge m$ e 0 caso contrário.

## Plenitude em categorias discretas

Se a categoria fonte é discreta, todo hom-conjunto entre objetos distintos é vazio e todo conjunto de endomorfismos tem apenas a identidade. Em um alvo discreto vale o mesmo, de modo que, para todo par de objetos, a aplicação induzida sobre hom-conjuntos é uma bijeção entre conjuntos vazios ou entre conjuntos unitários de identidades. Portanto, todo funtor de uma categoria discreta para uma categoria discreta é pleno, e há $m^n$ tais funtores de $n$ objetos para $m$ objetos.

## Teorema e esboço de prova

**Proposição.** Um funtor entre categorias finas é plenamente fiel se e somente se sua aplicação subjacente sobre objetos é um mergulho de ordem e, para cadeias, isso é equivalente a ser estritamente crescente.

- Prova. Seja $F$ um funtor entre categorias finas. Se $F$ é plenamente fiel e $F(x)\le F(y)$, então existe um único morfismo $F(x)\to F(y)$ no alvo, que deve ser a imagem de um morfismo $x\to y$ pela plenitude. Logo $x\le y$, de modo que $F$ reflete ordem. Reciprocamente, se $F$ reflete ordem, então $F(x)\le F(y)$ vale exatamente quando $x\le y$, de modo que cada aplicação sobre hom-conjuntos é uma bijeção entre um conjunto unitário e um conjunto unitário ou entre dois conjuntos vazios. Para uma cadeia total, a reflexão de ordem força $x<y$ a implicar $F(x)<F(y)$, pois $F(x)=F(y)$ tornaria tanto $x\le y$ quanto $y\le x$ verdadeiros, contradizendo a distinção.

## Exemplo resolvido

Uma sobrejeção monótona de uma cadeia de 5 elementos sobre uma cadeia de 3 elementos é determinada pela escolha de dois pontos de corte entre as 4 lacunas, o que dá $\binom{4}{2}=6$. Um funtor plenamente fiel de uma cadeia de 3 elementos para uma cadeia de 5 elementos é determinado pela escolha de 3 dos 5 elementos em ordem crescente, o que dá $\binom{5}{3}=10$. Um funtor de uma categoria discreta sobre 4 objetos para uma categoria discreta sobre 3 objetos tem $3^4=81$ escolhas e todas são plenas.

## Contraexemplo e erro comum

Um funtor pleno não precisa ser fiel nem injetivo sobre objetos. O funtor da categoria de um único objeto do grupo cíclico de ordem 2 para o grupo trivial de um único objeto envia ambos os elementos do grupo à identidade; ele é pleno porque o conjunto de endomorfismos do alvo é unitário e ele o atinge, mas não é fiel, pois os dois elementos da fonte colapsam. Isso mostra que a plenitude sozinha é fraca.

### Erro comum

Um erro comum é pensar que a plenitude implica sobrejetividade sobre objetos. A plenitude diz respeito apenas a morfismos entre imagens. Tome uma categoria fonte com um objeto e apenas seu morfismo identidade e uma categoria alvo com dois objetos $a,b$, em que $b$ não é isomorfo a $a$ e não há morfismos entre $a$ e $b$. O funtor que envia o objeto da fonte a $a$ é pleno porque o único hom-conjunto da fonte é a identidade unitária e ele se aplica bijetivamente sobre a identidade unitária de $a$. Ele não é sobrejetivo sobre objetos nem essencialmente sobrejetivo. A sobrejetividade essencial deve ser verificada separadamente.

## Conceitos relacionados

Esta lição se baseia em funtores fiéis e funtores covariantes. Ela conduz a funtores plenamente fiéis, equivalências de categorias e à caracterização de funtores plenamente fiéis como imersões que refletem isomorfismos.
