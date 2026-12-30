# Categorias e composição

Uma categoria reúne objetos matemáticos juntamente com morfismos que preservam estrutura, uma regra para compor morfismos compatíveis e um morfismo identidade em cada objeto. Os axiomas são deliberadamente mínimos: a composição é associativa e as identidades agem trivialmente. Esta lição detalha os axiomas, conta morfismos em categorias finitas e explica por que a categoria dos conjuntos é o modelo básico para exemplos concretos.

## Definição e notação

Uma **categoria** $\mathcal{C}$ consiste em uma classe de objetos, uma coleção $\operatorname{Hom}_{\mathcal{C}}(x,y)$ de morfismos para cada par ordenado de objetos, uma aplicação de composição $\operatorname{Hom}(y,z)\times\operatorname{Hom}(x,y)\to\operatorname{Hom}(x,z)$, escrita $(g,f)\mapsto g\circ f$, e uma identidade $1_x\in\operatorname{Hom}(x,x)$ para cada objeto $x$. A composição é associativa: $(h\circ g)\circ f=h\circ(g\circ f)$ sempre que os compostos estiverem definidos. As identidades satisfazem $f\circ 1_x=f$ e $1_y\circ f=f$ para todo $f\in\operatorname{Hom}(x,y)$. Os conjuntos de morfismos são dois a dois disjuntos, de modo que todo morfismo tem domínio e contradomínio únicos.

## Objetos, conjuntos de morfismos e contagens totais de morfismos

Como os conjuntos de morfismos particionam os morfismos, o número total de morfismos em uma categoria finita é a soma das cardinalidades de todos os seus conjuntos de morfismos. Se uma categoria finita tem $n$ objetos, $k$ endomorfismos em cada objeto incluindo a identidade e $m$ morfismos de $x$ para $y$ para cada par ordenado de objetos distintos, então o total é $nk+n(n-1)m$. O fator $n(n-1)$ conta pares ordenados de objetos distintos porque um morfismo de $x$ para $y$ é diferente de um morfismo de $y$ para $x$.

## Composição e associatividade

A composição é definida apenas para pares composáveis: $f\in\operatorname{Hom}(a,b)$ seguido de $g\in\operatorname{Hom}(b,c)$ produz $g\circ f\in\operatorname{Hom}(a,c)$. A associatividade nos permite escrever $h\circ g\circ f$ sem parênteses. Em uma categoria finita em que cada conjunto de morfismos entre objetos distintos tem $k$ morfismos, um par composável com três objetos distintos é escolhido selecionando a tripla ordenada $(a,b,c)$ de $n(n-1)(n-2)$ maneiras e, em seguida, selecionando $f$ e $g$ de $k$ maneiras cada, o que dá $n(n-1)(n-2)k^2$ pares.

## Modelos finitos na categoria dos conjuntos

A categoria $\mathbf{Set}$ tem conjuntos como objetos e funções como morfismos, com a composição usual e as funções identidade. Para conjuntos finitos, um morfismo de um conjunto de $n$ elementos para um conjunto de $m$ elementos é uma função, logo há $m^n$ morfismos: cada uma das $n$ entradas escolhe uma das $m$ saídas de forma independente. Essa contagem finita é o modelo contra o qual as definições estruturais do domínio são testadas.

## Teorema e esboço de prova

**Teorema.** Em qualquer categoria, as identidades são únicas e um isomorfismo tem inverso único.

- Prova. Suponha que $e$ e $e'$ sejam ambas identidades em um objeto $x$. Então $e=e\circ e'=e'$ pela lei da identidade à esquerda para $e'$ e pela lei da identidade à direita para $e$. Se $f:x\to y$ tem inversos $g$ e $g'$, então $g=g\circ 1_y=g\circ(f\circ g')=(g\circ f)\circ g'=1_x\circ g'=g'$ pela associatividade e pelas equações de inverso bilateral. Portanto, os inversos são únicos quando existem.

## Exemplo resolvido

Uma categoria finita tem 4 objetos. Cada objeto tem 2 endomorfismos incluindo sua identidade e cada par ordenado de objetos distintos tem 3 morfismos. Os endomorfismos somam $4\cdot 2=8$. Os pares ordenados distintos somam $4\cdot 3=12$ e contribuem com $12\cdot 3=36$ morfismos. A categoria tem, portanto, $8+36=44$ morfismos no total.

## Contraexemplo e erro comum

Um grafo direcionado com objetos 1,2 e uma seta $f:1\to 2$ não é uma categoria. Não há identidade $1_1$ no objeto 1, então o axioma da identidade falha. Acrescentar $1_1,1_2$ mas ainda omitir um composto para qualquer par composável também falha no requisito de fechamento, porque uma categoria exige que todo composto exista.

### Erro comum

Um erro comum é contar apenas os morfismos que não são identidades ou esquecer que as $n$ identidades pertencem aos $n$ conjuntos de endomorfismos. Na fórmula contada acima, $k$ já inclui a identidade em cada objeto. Contar as identidades duas vezes ou omiti-las altera o total em $n$.

## Conceitos relacionados

Esta lição se apoia em homomorfismos de módulos e complexos de cadeias. Ela fornece a base para monomorfismos e epimorfismos, categorias opostas, funtores e propriedades universais.
