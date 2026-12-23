# Indução estrutural

Objetos definidos recursivamente são provados recursivamente. A **indução estrutural** tem um caso por regra da definição: o caso base prova a propriedade para os objetos que a definição constrói a partir do nada, e o passo prova-a para um objeto construído por uma regra, assumindo-a para os objetos que essa regra utilizou.

## Indução sobre uma definição

Tome a definição "uma árvore binária é uma folha, ou um nó com uma subárvore esquerda e uma direita". Uma propriedade \(P\) vale para toda árvore desse tipo se valer para toda folha, e se, sempre que valer para duas árvores, valer para o nó construído a partir delas.

Essa é exatamente a forma da indução comum, com a definição ocupando o lugar de "\(n\) segue \(n-1\)". A diferença é que uma regra pode consumir vários objetos menores, e é por isso que a hipótese cobre todos eles, e não apenas o predecessor imediato.

## Os dois casos

Para a definição de árvore, o caso base é uma única folha e o passo é um nó com duas subárvores. Provar que toda árvore binária cheia tem um número ímpar de nós segue assim: uma folha tem um nó; um nó com subárvores de \(2a+1\) e \(2b+1\) nós tem \(2a+2b+3\), que é ímpar.

Para uma gramática como \(S \to a \mid aS\), o caso base é a cadeia \(a\) e o passo acrescenta um \(a\) à frente de uma cadeia que já se sabe ter a propriedade. Cadeias construídas assim têm comprimento igual ao seu número de \(a\)'s, e a prova de dois casos escreve-se por si.

## Escolhendo o princípio

Use indução estrutural quando o objeto é definido por regras em vez de por um número, e use indução forte quando o objeto é um número natural, mas o passo precisa de vários valores anteriores. Os dois são a mesma ideia, a recursão bem fundamentada, aplicada a ordens diferentes.

O que não funciona é a indução comum sobre "o número de vértices" quando o passo remove um vértice arbitrário: o que resta não precisa ser o mesmo tipo de objeto, e a hipótese não se aplica. Os casos têm de seguir a definição.
