# Isomorfismos e morfismos divididos

Um isomorfismo é um morfismo com inverso bilateral, a noção categórica de uma seta reversível. Monomorfismos divididos e epimorfismos divididos fornecem inversos unilaterais e conectam o cancelamento a retrações e seções. Esta lição enuncia as leis básicas, conta retrações divididas em conjuntos finitos e estuda pares inversos em grupoides finitos.

## Definição e notação

Um morfismo $f:x\to y$ é um **isomorfismo** se existe $g:y\to x$ com $g\circ f=1_x$ e $f\circ g=1_y$. Então $g$ é o inverso de $f$ e é único. Um **monomorfismo dividido** é um morfismo $i:x\to y$ com uma retração $r:y\to x$ satisfazendo $r\circ i=1_x$. Um **epimorfismo dividido** é um morfismo $p:y\to x$ com uma seção $s:x\to y$ satisfazendo $p\circ s=1_x$.

## Isomorfismos e inversos bilaterais

Ser um isomorfismo exige ambas as equações de inverso. Em $\mathbf{Set}$ os isomorfismos são bijeções, então um isomorfismo de um conjunto de $n$ elementos para um conjunto de $m$ elementos existe exatamente quando $n=m$ e, nesse caso, há $n!$ escolhas. O inverso de um isomorfismo é único e os isomorfismos são fechados sob composição: $(g\circ f)^{-1}=f^{-1}\circ g^{-1}$.

## Monomorfismos divididos e retrações

Um monomorfismo dividido é um monomorfismo que é seção de alguma retração. Em $\mathbf{Set}$ toda injeção $i:X\to Y$ se divide: escolha uma retração $r$ que envia cada ponto de $X$ de volta a si mesmo e envia cada elemento de $Y\setminus i(X)$ a qualquer elemento escolhido de $X$. Se $|X|=a$ e $|Y|=b$, o número de pares $(i,r)$ é $b(b-1)\cdots(b-a+1)\cdot a^{b-a}$. A injeção $i$ é escolhida primeiro e então os $b-a$ elementos restantes de $Y$ escolhem livremente suas imagens sob $r$.

## Pares inversos em grupoides finitos

Em um grupoide todo morfismo é um isomorfismo. Para uma união disjunta de $n$ cópias de um grupoide de um único objeto cujos morfismos formam um grupo cíclico de ordem $k$, a inversão emparelha cada morfismo com seu inverso. A equação $g^2=1$ tem uma solução em um grupo cíclico de ordem ímpar e duas soluções em um grupo cíclico de ordem par. Portanto, cada cópia tem $(k+1)/2$ ou $(k+2)/2$ pares inversos não ordenados e $n$ cópias multiplicam essa contagem por $n$.

## Teorema e esboço de prova

**Proposição.** Um morfismo é um isomorfismo se e somente se é ao mesmo tempo um monomorfismo dividido e um epimorfismo dividido.

- Prova. Se $f$ tem inverso $g$, então $g$ é ao mesmo tempo uma retração e uma seção de $f$. Reciprocamente, suponha que $r\circ f=1_x$ e $f\circ s=1_x$ para o mesmo morfismo $f:x\to y$. Então $r=r\circ 1_y=r\circ(f\circ s)=(r\circ f)\circ s=1_x\circ s=s$. Assim, o inverso unilateral é igual em ambos os lados e $f$ tem um inverso bilateral.

## Exemplo resolvido

Em $\mathbf{Set}$ tome $|X|=2$ e $|Y|=4$. As injeções $i:X\to Y$ são em número de $4\cdot 3=12$. Para cada injeção, os dois pontos restantes de $Y$ escolhem cada um um dos 2 pontos de $X$ como sua imagem sob $r$, dando $2^2=4$ retrações. Assim, há $12\cdot 4=48$ pares de retração dividida. Em um grupo cíclico de ordem 6, a inversão fixa os dois elementos de ordem no máximo 2 e emparelha os outros 4 elementos em 2 pares, dando 4 pares inversos não ordenados ou 12 ao longo de três cópias disjuntas.

## Contraexemplo e erro comum

Na categoria dos espaços topológicos, a inclusão de um intervalo fechado no plano é um monomorfismo, mas não um monomorfismo dividido: uma aplicação contínua do plano sobre o intervalo contradiria a invariância do domínio. Portanto, nem todo monomorfismo em uma categoria se divide, ainda que toda injeção de conjuntos se divida.

### Erro comum

Um erro comum é pensar que um morfismo ter um inverso à esquerda e um inverso à direita separadamente garante um inverso bilateral sem verificar que as equações bilaterais usam o mesmo morfismo. A prova acima mostra que isso é verdade para o mesmo morfismo $f$; no entanto, um monomorfismo que não é dividido não tem inverso à esquerda algum e um bimorfismo não precisa ser um isomorfismo em uma categoria geral.

## Conceitos relacionados

Esta lição se baseia em monomorfismos e epimorfismos. Ela conduz a grupoides, pares inversos em categorias finitas e à definição de categorias equivalentes, que exigem apenas isomorfismos naturais em vez de inversos estritos.
