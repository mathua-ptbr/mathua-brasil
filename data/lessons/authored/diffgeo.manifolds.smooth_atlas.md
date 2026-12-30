# Atlas suaves e aplicações de transição

Um atlas suave especifica como coordenadas euclidianas locais se encaixam em uma variedade. A diferenciabilidade é intrínseca porque aplicações de transição suaves transportam derivadas entre cartas.

## Definição

Seja $M$ um espaço de Hausdorff com base enumerável. Uma carta é um par $(U,\varphi)$ em que $U\subseteq M$ é aberto e $\varphi:U\to V\subseteq\mathbb R^n$ é um homeomorfismo sobre um conjunto aberto, com $n\ge1$ fixado. Um atlas suave é uma família de cartas que cobre $M$, $\{(U_\alpha,\varphi_\alpha)\}$, tal que toda aplicação de transição $\varphi_\beta\circ\varphi_\alpha^{-1}$ é suave na interseção aberta $\varphi_\alpha(U_\alpha\cap U_\beta)$. Um atlas maximal é uma estrutura suave. Interseções vazias são permitidas, e a dimensão $n$ é localmente constante.

## Teorema e demonstração

**Teorema.** As aplicações de transição satisfazem a identidade de cociclo em interseções triplas,
$$(\varphi_\gamma\circ\varphi_\alpha^{-1})=(\varphi_\gamma\circ\varphi_\beta^{-1})\circ(\varphi_\beta\circ\varphi_\alpha^{-1}).$$
Se uma função $f:M\to\mathbb R$ é suave em uma carta nas proximidades de cada ponto, então ela é suave em toda carta compatível.

**Esboço da demonstração.** A identidade de cociclo é a associatividade da composição. Para a suavidade, escreva $f\circ\varphi_\alpha^{-1}=(f\circ\varphi_\beta^{-1})\circ(\varphi_\beta\circ\varphi_\alpha^{-1})$ em uma interseção. A composição de aplicações suaves entre subconjuntos abertos do espaço euclidiano é suave pela regra da cadeia. Isso usa que a aplicação de transição é suave em toda a interseção, e não apenas em um ponto.

## Exemplo resolvido

Em $S^1$, use a projeção estereográfica a partir do polo norte $N=(0,1)$ com coordenada $u=x/(1-y)$ e a partir do polo sul $S=(0,-1)$ com coordenada $v=x/(1+y)$. Em $S^1\setminus\{N,S\}$ calcula-se $v=1/u$. A aplicação de transição em $\mathbb R\setminus\{0\}$ tem derivada $-1/u^2$. Em $u=2$ essa derivada é igual a $-1/4$, que é finita e não nula, de modo que as duas cartas formam um atlas suave.

## Contraexemplo

Dê a $\mathbb R$ as cartas $\varphi_1(x)=x$ e $\varphi_2(x)=x^{1/3}$. Ambas são homeomorfismos sobre $\mathbb R$, mas a transição $\varphi_2\circ\varphi_1^{-1}(x)=x^{1/3}$ não é diferenciável em 0. O par é um atlas topológico, mas não um atlas suave.

## Erros comuns

Um erro comum é pensar que quaisquer cartas topológicas tornam um espaço suave. A suavidade é uma propriedade das aplicações de transição. Outro erro é insistir em trabalhar em um atlas maximal; uma carta basta localmente, porque transições suaves tornam o resultado independente da carta.

## Conceitos relacionados

Baseia-se em fibrados tangentes e variedades com bordo. Leva a aplicações suaves e difeomorfismos, partições da unidade suaves e grupos de Lie matriciais.
