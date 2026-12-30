# Groupoides

Um grupoide é uma categoria na qual todo morfismo é invertível, de modo que seus morfismos se comportam como simetrias entre objetos. Uniões disjuntas de grupos, espaços com grupoides fundamentais e equivalências fornecem exemplos. Esta lição define grupoides, conta pares inversos em grupoides finitos e relaciona grupoides conexos a grupos de automorfismos.

## Definição e notação

Um **grupoide** é uma categoria $\mathcal{G}$ na qual todo morfismo $f:x\to y$ tem um inverso $f^{-1}:y\to x$ satisfazendo $f^{-1}\circ f=1_x$ e $f\circ f^{-1}=1_y$. As classes de isomorfismo de objetos são as componentes conexas do grupoide. Um grupoide com um único objeto é um grupo. Um grupoide conexo com objeto $x$ é equivalente ao grupoide de um único objeto com morfismos $\operatorname{Aut}(x)$.

## Grupoides e invertibilidade

Todo morfismo em um grupoide é um isomorfismo. Uma união disjunta de $n$ cópias do grupoide de um único objeto com $k$ morfismos formando um grupo cíclico de ordem $k$ tem $nk$ morfismos no total. O subgrupo de morfismos de um objeto para si mesmo é um grupo, e um grupoide sem morfismos entre objetos distintos é simplesmente uma coleção disjunta de grupos.

## Pares inversos em grupoides finitos

A inversão é uma involução sobre os morfismos de um grupoide, emparelhando cada morfismo com seu inverso. Em um grupo cíclico de ordem $k$, os elementos auto-inversos são soluções de $g^2=1$: há um tal elemento quando $k$ é ímpar e dois quando $k$ é par. O número de pares inversos não ordenados é, portanto, $(k+1)/2$ para $k$ ímpar e $(k+2)/2$ para $k$ par por cópia do grupoide.

## Grupoides conexos e grupos de automorfismos

Em um grupoide conexo, para quaisquer objetos $x$ e $y$ o conjunto de isomorfismos $x\to y$ é um torsor para o grupo de automorfismos em $y$: fixando um isomorfismo $h:x\to y$, todo outro é da forma $\alpha\circ h$ com $\alpha\in\operatorname{Aut}(y)$. Se todo objeto tem $k$ automorfismos e há $n$ objetos, cada um dos $n^2$ pares ordenados de objetos tem $k$ morfismos, de modo que o grupoide tem $n^2k$ morfismos.

## Teorema e esboço de prova

**Proposição.** Um grupoide conexo é equivalente ao grupo $\operatorname{Aut}(x)$ visto como categoria de um único objeto, e um grupoide é equivalente a uma união disjunta de grupos indexada por suas componentes conexas.

- Prova. Escolha um objeto $x$. Enviar $x$ ao grupoide de um único objeto sobre $\operatorname{Aut}(x)$ e todo outro objeto $y$ a esse mesmo objeto define um funtor se, para cada $y$, escolhe-se um isomorfismo $y\to x$ e usa-se a conjugação induzida nos conjuntos de homomorfismos. Esse funtor é plenamente fiel porque os conjuntos de homomorfismos são torsores não vazios e é essencialmente sobrejetor porque todo objeto é isomorfo a $x$. Aplicando a construção componente a componente, obtém-se uma equivalência com a união disjunta dos grupos de automorfismos.

## Exemplo resolvido

Tome um grupoide conexo com 4 objetos e 3 automorfismos em cada objeto. Cada um dos 16 pares ordenados de objetos tem 3 morfismos, de modo que há $16\cdot3=48$ morfismos. Uma união disjunta de 5 cópias de um grupo cíclico de ordem 7 tem $5\cdot7=35$ morfismos e $5\cdot4=20$ pares inversos não ordenados, porque 7 é ímpar e cada cópia tem $(7+1)/2=4$ pares.

## Contraexemplo e erro comum

Uma categoria na qual algum morfismo deixa de ser invertível não é um grupoide. A categoria dos conjuntos finitos tem a aplicação de um conjunto de dois elementos para um conjunto de um elemento que colapsa ambos os pontos; ela não pode ter inverso, pois um inverso teria de distinguir os dois pontos. Assim, $\mathbf{Set}$ está longe de ser um grupoide.

### Erro comum

Um erro comum é supor que todo objeto de um grupoide deve ter o mesmo número de automorfismos. Em um grupoide desconexo, uma componente pode ser um grupo trivial de ordem 1 e outra um grupo cíclico de ordem 5. Somente dentro de uma única componente conexa todos os grupos de automorfismos são isomorfos por conjugação ao longo dos isomorfismos de conexão.

## Conceitos relacionados

Esta lição se baseia em isomorfismos e grupos. Ela conduz a equivalências de categorias, esqueletos, grupoides classificantes e à forma grupoide dos mergulhos de Yoneda e Cayley.
