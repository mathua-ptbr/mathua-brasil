# Fibrados associados e representações

Um fibrado associado torce um espaço de representação fixo pelos dados de transição de um fibrado principal. Os próprios fibrados vetoriais são associados aos seus fibrados de referenciais por meio da representação padrão.

## Definição

Seja $\pi:P\to M$ um $G$-fibrado principal e seja $\rho:G\to\mathrm{GL}(V)$ uma representação suave sobre um espaço vetorial real ou complexo de dimensão finita $V$. Use a ação diagonal à direita sobre $P\times V$ dada por
$$(p,v)\cdot g=(p\cdot g,\rho(g^{-1})v).$$
O fibrado associado é o quociente
$$P\times_\rho V=(P\times V)/G,\qquad \pi_\rho([p,v])=\pi(p).$$
Sua fibra sobre $p\in M$ é isomorfa a $V$ e seu posto é $\dim V$. Exemplos incluem o fibrado vetorial original associado ao seu fibrado de referenciais por meio da representação padrão e o fibrado adjunto associado por meio da representação adjunta.

## Teorema e demonstração

**Teorema.** O fibrado associado $P\times_\rho V\to M$ é um fibrado vetorial suave de posto $\dim V$ e dimensão total $\dim M+\dim V$. Se as trivializações locais de $P$ têm funções de transição $g_{\alpha\beta}:U_\alpha\cap U_\beta\to G$, as funções de transição do fibrado associado são $\rho(g_{\alpha\beta}):U_\alpha\cap U_\beta\to\mathrm{GL}(V)$. As seções suaves do fibrado associado correspondem bijetivamente a funções equivariantes suaves $f:P\to V$ que satisfazem $f(p\cdot g)=\rho(g^{-1})f(p)$. O produto tensorial e o dual de fibrados associados correspondem ao produto tensorial e às representações duais.

**Esboço da demonstração.** O quociente por uma ação livre e própria é uma variedade suave e a projeção é uma submersão. Sobre um aberto trivializante $U\subseteq M$ com $P|_U\cong U\times G$, a aplicação $U\times V\to (P\times_\rho V)|_U$ dada por $(x,v)\mapsto[(x,e),v]$ é uma bijeção suave e linear nas fibras; ela fornece uma trivialização local. Nas interseções, as aplicações de transição são exatamente $\rho(g_{\alpha\beta})$, e a identidade de cociclo se preserva sob o homomorfismo $\rho$. Como $G$ age por transformações lineares sobre $V$, as aplicações de transição das fibras pertencem a $\mathrm{GL}(V)$, o que prova que se trata de um fibrado vetorial. Uma seção $s(x)=[p,v]$ está bem definida exatamente quando trocar o levantamento $p$ por multiplicação à direita por $g$ altera $v$ por $\rho(g^{-1})$, o que é a equivariância. A dimensão total soma as dimensões da base e da fibra pela trivialidade local.

## Exemplo resolvido

Tome o fibrado de referenciais ortonormais orientados de uma variedade riemanniana orientada de dimensão 3, com grupo de estrutura $\mathrm{SO}(3)$. A representação padrão sobre $V=\mathbb R^3$ tem dimensão 3, e o fibrado associado é o fibrado tangente $TM$, cuja dimensão total é $3+3=6$. A representação adjunta de $\mathrm{SO}(3)$ tem dimensão 3, dando um fibrado associado de posto 3 e dimensão total 6. Para uma representação complexa de posto dois $\rho$ sobre $V=\mathbb C^2$ de dimensão real 4 sobre uma base de dimensão 3, o fibrado vetorial real associado tem dimensão total $3+4=7$.

## Contraexemplo

Representações diferentes do mesmo grupo de estrutura podem produzir fibrados associados não isomorfos de mesmo posto. Sobre a circunferência $S^1$ com grupo de estrutura $\mathbb Z_2$, a representação trivial sobre $\mathbb R^1$ dá o fibrado de retas trivial, enquanto a representação de sinal $\rho(-1)=-1$ dá o fibrado de retas real de Möbius não trivial. Ambas as fibras são unidimensionais, mas um fibrado é trivial e o outro não.

## Erros comuns

A fibra de um fibrado associado é o espaço de representação $V$, não o grupo $G$. A condição de equivariância inclui o inverso $\rho(g^{-1})$ dependendo da convenção de ação à direita, e omitir o inverso quebra o cociclo. Além disso, o posto do fibrado associado é $\dim V$ mesmo quando o fibrado principal é não trivial.

## Conceitos relacionados

Baseia-se em fibrados principais e teoria de representações. Conduz a conexões sobre fibrados associados, transformações de gauge, representações de holonomia e formas de Chern-Weil.
