# Categoria de Kleisli de uma mônada

Toda mônada dá origem a uma categoria de Kleisli cujos morfismos são flechas de Kleisli, que levam um objeto a um alvo envolto pela mônada. A composição usa a multiplicação da mônada para achatar camadas aninhadas, e a adjunção livre associada à mônada fatora-se por essa categoria. Esta aula define os morfismos de Kleisli, conta-os para as mônadas das partes e do leitor e calcula pares de Kleisli composáveis.

## Definição e notação

Dada uma mônada $(T,\eta,\mu)$ sobre $\mathcal{C}$, a **categoria de Kleisli** $\mathcal{C}_T$ tem os mesmos objetos que $\mathcal{C}$. Um morfismo de $X$ para $Y$ em $\mathcal{C}_T$ é um morfismo $f:X\to T(Y)$ em $\mathcal{C}$. A identidade em $X$ é $\eta_X:X\to T(X)$ e a composição de $f:X\to T(Y)$ com $g:Y\to T(Z)$ é $g\star f=\mu_Z\circ T(g)\circ f:X\to T(Z)$.

## Morfismos de Kleisli

Na categoria de Kleisli da mônada das partes covariante $T=\mathcal{P}$, um morfismo de $A$ para $B$ é uma função $A\to\mathcal{P}(B)$, equivalentemente uma relação de $A$ para $B$. Se $A$ tem $a$ elementos e $B$ tem $b$ elementos, $\mathcal{P}(B)$ tem $2^b$ elementos, logo há $(2^b)^a=2^{ab}$ morfismos de Kleisli de $A$ para $B$.

## Composição de Kleisli na mônada das partes

A composição de duas relações $A\to B$ e $B\to C$ é a composição relacional. O número de pares de Kleisli composáveis de $A$ para $B$ e depois de $B$ para $C$ é o produto dos números de morfismos em cada etapa. Se $|A|=a$, $|B|=b$ e $|C|=c$, há $2^{ab}$ morfismos $A\to B$ e $2^{bc}$ morfismos $B\to C$, logo o número de pares composáveis ordenados é $2^{ab}\cdot2^{bc}=2^{b(a+c)}$.

## Categoria de Kleisli da mônada do leitor

Para a mônada do leitor $T(Y)=Y^A$ com $|A|=a$, um morfismo de Kleisli de $X$ para $Y$ é uma função $X\to Y^A$, equivalentemente uma função $X\times A\to Y$. Se $|X|=x$ e $|Y|=y$, então $|Y^A|=y^a$ e há $(y^a)^x=y^{ax}$ morfismos de Kleisli de $X$ para $Y$.

## Teorema e esboço de prova

**Proposição.** A categoria de Kleisli $\mathcal{C}_T$ é uma categoria e as leis de unidade e multiplicação da mônada são exatamente as leis de identidade e associatividade da composição de Kleisli.

- Prova. A lei de identidade $f\star\eta_X=\mu_Y\circ T(f)\circ\eta_X=f$ segue da naturalidade de $\eta$ e da lei da unidade à direita $\mu\circ T\eta=1$. De modo análogo, $\eta_Y\star f=\mu_Y\circ T(\eta_Y)\circ f=f$ usa a naturalidade de $\eta$ e a lei da unidade à esquerda $\mu\circ\eta T=1$. A associatividade $(h\star g)\star f=h\star(g\star f)$ expande-se na lei de associatividade de $\mu$ juntamente com a naturalidade de $\mu$: ambos os lados são $\mu_Z\circ\mu_{T(Z)}\circ T^2(h)\circ T(g)\circ f$ a menos da equação de associatividade da mônada. Assim, os dados de Kleisli formam uma categoria.

## Exemplo resolvido

Para a mônada das partes com $|A|=2$, $|B|=3$ e $|C|=2$, há $2^{2\cdot3}=2^6=64$ morfismos de Kleisli $A\to B$ e $2^{3\cdot2}=2^6=64$ morfismos $B\to C$, o que dá $64^2=4096=2^{12}$ pares composáveis. Para a mônada do leitor com $|X|=2$, $|A|=3$ e $|Y|=2$, há $2^{2\cdot3}=2^6=64$ morfismos de Kleisli de $X$ para $Y$.

## Contraexemplo e erro comum

A categoria de Kleisli não é, em geral, equivalente à categoria de Eilenberg-Moore, a menos que a mônada satisfaça condições especiais. Para a mônada das partes, os morfismos de Kleisli são relações, enquanto as álgebras de Eilenberg-Moore são semirretículos completos com junção, de modo que as duas categorias têm objetos diferentes e não são equivalentes. Elas estão relacionadas pelo funtor de comparação de Kleisli para Eilenberg-Moore.

### Erro comum

Um erro comum é definir a composição de Kleisli como a composição usual $g\circ f$. Como $f$ chega em $T(Y)$ e $g$ espera uma entrada em $Y$, o composto sequer tem tipo compatível; é preciso aplicar $T(g)$ para obter $T(T(Z))$ e então achatar com $\mu_Z$. Omitir a etapa de multiplicação deixa um valor em $T(T(Z))$ em vez de $T(Z)$.

## Conceitos relacionados

Esta aula baseia-se em mônadas e adjunções. Ela conduz às categorias de Eilenberg-Moore, à adjunção de Kleisli, ao teorema de comparação e à semântica categórica das computações.
