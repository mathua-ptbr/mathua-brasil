# Seções e referenciais locais

Seções escolhem um vetor em cada fibra, e referenciais locais trivializam um fibrado sobre uma carta. As mudanças de referencial agem por matrizes invertíveis e controlam como as componentes das seções e as derivadas se transformam.

## Definição

Seja $\pi:E\to M$ um fibrado vetorial suave de posto $r$. Uma seção suave é uma aplicação suave $s:M\to E$ com $\pi\circ s=\mathrm{id}_M$. Um referencial local sobre um aberto $U\subseteq M$ é uma tupla de seções suaves $e_1,\dots,e_r$ de $E|_U$ que são linearmente independentes em cada ponto, equivalentemente uma trivialização local $U\times\mathbb R^r\cong E|_U$. Em um referencial, uma seção é $s=\sum_{i=1}^r s^ie_i$ com funções componentes suaves $s^i$. Se $\{e_i\}$ e $\{\tilde e_i\}$ são dois referenciais, então $\tilde e_j=\sum_i A_i{}^j e_i$ para uma aplicação suave $A:U\to\mathrm{GL}(r,\mathbb R)$ e as componentes se transformam por $s^j=\sum_i A_i{}^j\tilde s^i$.

## Teorema e demonstração

**Teorema.** Um fibrado vetorial de posto $r$ é trivial sobre $U$ se e somente se admite um referencial local sobre $U$, e globalmente trivial se e somente se admite um referencial global. Para um referencial local com coeficientes de conexão, a primeira derivada covariante de uma seção envolve $r$ funções componentes e suas derivadas parciais nas $n$ direções coordenadas. Em uma variedade $n$-dimensional fechada e orientada, um campo vetorial tangente tem zeros isolados cujos índices somam a característica de Euler $\chi(M)$ (Poincaré-Hopf); em particular, $S^2$ não admite nenhum campo vetorial tangente que não se anule em ponto algum.

**Esboço da demonstração.** Se um referencial local existe, ele define um isomorfismo linear $U\times\mathbb R^r\to E|_U$ por $(p,a^1,\dots,a^r)\mapsto\sum_i a^i e_i(p)$, que é uma trivialização suave de fibrado porque os coeficientes do referencial são linearmente independentes. Reciprocamente, uma trivialização fornece as seções da base padrão. Em um referencial local, uma seção é uma tupla de $r$ funções suaves; derivar ao longo de $n$ direções coordenadas produz $r\cdot n$ termos escalares de derivadas parciais antes que os termos de conexão sejam adicionados. Para Poincaré-Hopf, perturbe um campo vetorial genérico de modo que seus zeros sejam isolados e não degenerados; a soma dos índices locais é invariante por homotopia e é igual a $\chi(M)$ pelo teorema do índice, enquanto um campo que não se anula tem conjunto de zeros vazio e forçaria $\chi(M)=0$.

## Exemplo resolvido

Em uma variedade 2-dimensional, o fibrado tangente tem posto 2. Em um referencial de coordenadas local, uma seção $(s^1,s^2)$ tem componentes da primeira derivada covariante $\partial_i s^a+\sum_b\Gamma^a_{ib}s^b$, de modo que há $2\cdot2=4$ termos escalares de derivadas parciais provenientes das duas componentes ao longo de duas direções coordenadas. Na esfera redonda, um campo vetorial tangente rotacional se anula nos polos norte e sul, cada um com índice $+1$, e a soma $1+1=2$ é igual a $\chi(S^2)=2$. Para uma mudança de referencial em posto três com matriz diagonal $\operatorname{diag}(2,3,5)$, o determinante de transição é $2\cdot3\cdot5=30$.

## Contraexemplo

O fibrado de retas de Möbius sobre $S^1$ tem um referencial local em cada carta, mas nenhum referencial global, porque a função de transição é $-1$ nas sobreposições. No toro $T^2=\mathbb R^2/\mathbb Z^2$, o campo vetorial constante $\partial_x$ é um campo vetorial tangente global que não se anula em ponto algum, o que é consistente com $\chi(T^2)=0$. Em $S^2$, todo campo vetorial tangente se anula em algum ponto, o que é consistente com $\chi(S^2)=2$. Assim, a existência de uma seção não nula é obstruída pela topologia, e não apenas pela suavidade.

## Erros comuns

Um fibrado de posto igual à dimensão da base não precisa ter uma seção não nula quando a característica de Euler é não nula, como mostra $TS^2$. Reciprocamente, uma variedade fechada de dimensão par pode ter uma seção não nula se sua característica de Euler se anula, como no toro. Além disso, um referencial local não é um objeto global; as mudanças de referencial são matrizes invertíveis, e as componentes de uma seção dependem do referencial escolhido.

## Conceitos relacionados

Baseia-se em fibrados vetoriais. Conduz a fibrados de referenciais principais, conexões, curvatura e à classe de Euler.
