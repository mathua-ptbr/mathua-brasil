# Quantificadores aninhados e suas negações

Uma afirmação quantificada com dois quantificadores tem uma ordem, e a ordem muda o significado. \(\forall x\, \exists y\, (x < y)\) diz que todo \(x\) tem algum \(y\) maior; \(\exists y\, \forall x\, (x < y)\) diz que um único \(y\) é maior que todo \(x\). Sobre os inteiros, a primeira é verdadeira e a segunda é falsa, portanto elas não são intercambiáveis.

## Ordem dos quantificadores

Leia os quantificadores da esquerda para a direita e deixe que cada um dependa apenas das variáveis já fixadas. Em \(\forall x\, \exists y\), o \(y\) pode ser escolhido depois de ver o \(x\), e é por isso que ele pode ser uma função de \(x\). Em \(\exists y\, \forall x\), o \(y\) é escolhido primeiro e deve funcionar para todo \(x\) depois disso.

A implicação é unidirecional: \(\exists y\, \forall x\, P(x,y)\) implica \(\forall x\, \exists y\, P(x,y)\), e a recíproca é falsa. As afirmações na forma "existe uma escolha uniforme" são as mais fortes.

## Negar uma afirmação quantificada

A negação inverte cada quantificador e nega a afirmação interna: \(\lnot \forall x\, P(x)\) é \(\exists x\, \lnot P(x)\), e \(\lnot \exists x\, P(x)\) é \(\forall x\, \lnot P(x)\). Para quantificadores aninhados, a regra se aplica da esquerda para a direita, e a relação em si só é negada no final.

Assim, a negação de \(\forall x\, \exists y\, (x < y)\) é \(\exists x\, \forall y\, (x \ge y)\): algum \(x\) é pelo menos tão grande quanto todo \(y\). Observe que a negação de uma desigualdade nem sempre é uma inversão: \(\ge\) é a negação de \(<\), e \(>\) não é.

## O que a ordem custa

As duas ordens diferem exatamente em se uma testemunha pode depender da variável anterior. Uma prova de \(\forall x\, \exists y\) pode construir \(y\) a partir de \(x\), então uma fórmula como \(y = x+1\) é uma testemunha válida. Uma prova de \(\exists y\, \forall x\) deve exibir um único valor antes que qualquer \(x\) apareça, e é por isso que tais afirmações são raras fora de contextos finitos e por que suas negações são fáceis de provar quando elas falham.
