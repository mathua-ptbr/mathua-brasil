# Extensões simétricas e índices de deficiência de von Neumann

Uma expressão diferencial formal como o momento $-i\frac{d}{dx}$ ou o laplaciano radial $-\frac{d^2}{dr^2}$ atua inicialmente sobre funções de onda suaves de suporte compacto $C_c^{\infty}(\Omega)$, onde a integração por partes a torna simétrica. No entanto, a mecânica quântica física exige um operador autoadjunto para gerar evolução unitária via teorema de Stone. A teoria das extensões de von Neumann resolve o problema de classificação completamente: dois inteiros não negativos — os índices de deficiência $(n_+, n_-)$ — determinam se um operador simétrico fechado já é autoadjunto, se não admite nenhuma extensão autoadjunta ou se admite toda uma família $\mathrm{U}(n)$ de condições de contorno fisicamente distintas.

## Domínios do adjunto e a transformada de Cayley

Seja $T$ um operador simétrico fechado densamente definido em $\mathcal{H}$, de modo que $T \subset T^{*}$ (ou seja, $\mathcal{D}(T) \subset \mathcal{D}(T^{*})$ e $T^{*}|_{\mathcal{D}(T)} = T$). Para qualquer $z \in \mathbb{C} \setminus \mathbb{R}$, a simetria implica $\|(T - zI)\psi\|^2 = \|(T - \operatorname{Re}(z)I)\psi\|^2 + (\operatorname{Im} z)^2\|\psi\|^2 \ge (\operatorname{Im} z)^2\|\psi\|^2$, logo $\operatorname{Ran}(T - zI)$ é um subespaço fechado de $\mathcal{H}$. Seu complemento ortogonal é o **subespaço de deficiência** $\mathcal{K}_z = \operatorname{Ran}(T - \bar{z}I)^{\perp} = \ker(T^{*} - zI)$. A **transformada de Cayley** $V = (T - iI)(T + iI)^{-1}$ aplica $\operatorname{Ran}(T + iI)$ isometricamente sobre $\operatorname{Ran}(T - iI)$, transformando a busca por extensões autoadjuntas de $T$ na extensão de uma isometria parcial $V$ a um operador unitário em $\mathcal{H}$.

## Índices de deficiência e o critério de von Neumann

Os **índices de deficiência** de um operador simétrico fechado $T$ são $n_+ = \dim \ker(T^{*} - iI)$ e $n_- = \dim \ker(T^{*} + iI)$ (alguns textos trocam $\pm i$; a condição $n_+ = n_-$ é invariante). Notavelmente, $\dim \ker(T^{*} - zI)$ é constante em todo o semiplano superior aberto $\operatorname{Im} z > 0$ e constante em $\operatorname{Im} z < 0$. Pelo teorema fundamental de von Neumann, $T$ é autoadjunto se e somente se $(n_+, n_-) = (0, 0)$; $T$ admite extensões autoadjuntas se e somente se $n_+ = n_-$.

## Parametrização das extensões autoadjuntas por U(n)

Quando $n_+ = n_- = n < \infty$, cada extensão autoadjunta $T_U$ corresponde bijetivamente a um isomorfismo unitário $U \colon \mathcal{K}_+ \to \mathcal{K}_-$. Seu domínio é a soma direta $\mathcal{D}(T_U) = \{\psi_0 + \phi_+ + U\phi_+ : \psi_0 \in \mathcal{D}(T),\; \phi_+ \in \mathcal{K}_+\}$, com ação $T_U(\psi_0 + \phi_+ + U\phi_+) = T\psi_0 + i\phi_+ - iU\phi_+$. A dimensão real da variedade de parâmetros $\mathrm{U}(n)$ é $n^2$: para o momento em $[0, L]$, $(n_+, n_-) = (1, 1)$ dá um círculo $\mathrm{U}(1)$ de condições de contorno quase-periódicas $\psi(L) = e^{i\theta}\psi(0)$, enquanto $-\frac{d^2}{dx^2}$ em $[0, L]$ tem $(n_+, n_-) = (2, 2)$ dando uma família $\mathrm{U}(2)$ de quatro parâmetros que inclui condições de contorno de Dirichlet, Neumann e Robin.

## Definição

Seja $T$ um operador simétrico fechado densamente definido em um espaço de Hilbert complexo $\mathcal{H}$. Seus **subespaços de deficiência** e **índices de deficiência** são
$$\mathcal{K}_+ = \ker(T^{*} - iI), \qquad \mathcal{K}_- = \ker(T^{*} + iI),$$
$$n_+(T) = \dim \mathcal{K}_+, \qquad n_-(T) = \dim \mathcal{K}_-.$$
Um operador $T_0$ é **essencialmente autoadjunto** se seu fecho $\overline{T_0}$ é autoadjunto, equivalentemente $n_+(\overline{T_0}) = n_-(\overline{T_0}) = 0$.

## Teorema

**Teorema da Extensão de von Neumann.** Seja $T$ um operador simétrico fechado densamente definido em $\mathcal{H}$.
1. **Primeira fórmula de von Neumann**: $\mathcal{D}(T^{*}) = \mathcal{D}(T) \dotplus \mathcal{K}_+ \dotplus \mathcal{K}_-$ (soma direta, ortogonal no produto interno do gráfico $\langle \phi, \psi \rangle_T = \langle \phi, \psi \rangle + \langle T^{*}\phi, T^{*}\psi \rangle$).
2. $T$ admite extensões autoadjuntas se e somente se $n_+(T) = n_-(T)$, e quando $n_+(T) = n_-(T) = n$, as extensões autoadjuntas de $T$ estão em bijeção com operadores unitários $U \colon \mathcal{K}_+ \to \mathcal{K}_-$.

## Demonstração

Primeiro verifique a ortogonalidade no gráfico de $\mathcal{D}(T)$, $\mathcal{K}_+$ e $\mathcal{K}_-$. Para $\psi \in \mathcal{D}(T)$ e $\phi_\pm \in \mathcal{K}_\pm$,
$$\langle \psi, \phi_\pm \rangle_T = \langle \psi, \phi_\pm \rangle + \langle T\psi, \pm i\phi_\pm \rangle = \pm i\langle (T \pm iI)\psi, \phi_\pm \rangle = 0$$
porque $\mathcal{K}_\pm = \ker(T^{*} \mp iI) = \operatorname{Ran}(T \pm iI)^{\perp}$ (com produto interno linear na segunda entrada). De modo análogo, $\langle \phi_+, \phi_- \rangle_T = \langle \phi_+, \phi_- \rangle + \langle i\phi_+, -i\phi_- \rangle = \langle \phi_+, \phi_- \rangle - \langle \phi_+, \phi_- \rangle = 0$.

Se $w \in \mathcal{D}(T^{*})$ é ortogonal no gráfico a $\mathcal{D}(T) \oplus \mathcal{K}_+ \oplus \mathcal{K}_-$, então para todo $\psi \in \mathcal{D}(T)$, $\langle \psi, w \rangle + \langle T\psi, T^{*}w \rangle = 0$, o que significa $T^{*}w \in \mathcal{D}(T^{*})$ com $(T^{*})^2 w = -w$. Assim, $(T^{*} - iI)(T^{*} + iI)w = 0$, logo $(T^{*} + iI)w \in \mathcal{K}_+$. Enquanto isso, para qualquer $\phi_+ \in \mathcal{K}_+$, $\langle \phi_+, (T^{*} + iI)w \rangle = 0$ porque $w \perp_T \mathcal{K}_+$, forçando $(T^{*} + iI)w = 0$, portanto $w \in \mathcal{K}_-$. Como $w \perp_T \mathcal{K}_-$, $w = 0$. Isso prova a decomposição em soma direta.

Para (2), qualquer extensão simétrica fechada $S$ de $T$ corresponde a um subespaço $M \subset \mathcal{K}_+ \oplus \mathcal{K}_-$ no qual a forma simplética de contorno $B(\phi, \psi) = \langle T^{*}\phi, \psi \rangle - \langle \phi, T^{*}\psi \rangle$ se anula. Calculando em $\phi = \phi_+ + \phi_-$ obtém-se $B(\phi, \phi) = -2i(\|\phi_+\|^2 - \|\phi_-\|^2)$, logo $B$ se anula em $M$ se e somente se $\|\phi_+\| = \|\phi_-\|$ para todo $\phi_+ + \phi_- \in M$, isto é, $M$ é o gráfico de uma isometria $U \colon D_U \subset \mathcal{K}_+ \to \mathcal{K}_-$. A maximalidade (autoadjunção, $n_\pm(S) = 0$) vale se e somente se $D_U = \mathcal{K}_+$ e $\operatorname{Ran}(U) = \mathcal{K}_-$, o que exige $n_+ = n_-$ e torna $U$ unitário.

## Exemplo resolvido

Considere o operador de momento minimal $T = -i\frac{d}{dx}$ em $\mathcal{H} = L^2(0, 1)$ com domínio $\mathcal{D}(T) = H_0^1(0, 1) = \{\psi \in H^1(0, 1) : \psi(0) = \psi(1) = 0\}$. Seu adjunto é $T^{*} = -i\frac{d}{dx}$ em $\mathcal{D}(T^{*}) = H^1(0, 1)$. Resolva $T^{*}\phi_\pm = \pm i\phi_\pm$:
- $-i\phi_+' = i\phi_+ \implies \phi_+' = -\phi_+ \implies \phi_+(x) = c_+ e^{-x} \in L^2(0, 1)$, logo $n_+ = 1$.
- $-i\phi_-' = -i\phi_- \implies \phi_-' = \phi_- \implies \phi_-(x) = c_- e^{x} \in L^2(0, 1)$, logo $n_- = 1$.

Como $(n_+, n_-) = (1, 1)$, $T$ tem um círculo $\mathrm{U}(1)$ de extensões autoadjuntas $T_\alpha$ ($\alpha \in [0, 2\pi)$) com condição de contorno $\psi(1) = e^{i\alpha}\psi(0)$ e autovalores $k_m = 2\pi m + \alpha$ ($m \in \mathbb{Z}$).

## Contraexemplo

Na semirreta $\mathcal{H} = L^2(0, \infty)$, seja $T = -i\frac{d}{dx}$ em $H_0^1(0, \infty) = \{\psi \in H^1(0, \infty) : \psi(0) = 0\}$. Novamente $T^{*} = -i\frac{d}{dx}$ em $H^1(0, \infty)$, logo:
- $T^{*}\phi_+ = i\phi_+ \implies \phi_+(x) = c_+ e^{-x} \in L^2(0, \infty) \implies n_+ = 1$.
- $T^{*}\phi_- = -i\phi_- \implies \phi_-(x) = c_- e^{x} \notin L^2(0, \infty) \implies n_- = 0$.

Como $n_+ = 1 \neq 0 = n_-$, o teorema de von Neumann prova que $T$ **não tem nenhuma extensão autoadjunta** em $L^2(0, \infty)$: fisicamente, translações não podem ser unitárias em uma semirreta porque a probabilidade flui para fora ou para dentro da fronteira $x = 0$.

### Erro comum

Um erro frequente é supor que qualquer operador simétrico limitado inferiormente tem $(n_+, n_-) = (0, 0)$ (autoadjunção essencial). A limitação inferior garante apenas $n_+ = n_-$ (de modo que ao menos uma extensão autoadjunta existe, notadamente a extensão de Friedrichs); por exemplo, $-\frac{d^2}{dx^2}$ em $C_c^{\infty}(0, 1)$ é estritamente positivo, mas tem $(n_+, n_-) = (2, 2)$ e toda uma família $\mathrm{U}(2)$ de quatro parâmetros de extensões autoadjuntas.

## Conceitos relacionados

Esta aula baseia-se em Operadores simétricos e condições de domínio e nos axiomas de Dirac-von Neumann de espaço de Hilbert da mecânica quântica. Ela fornece a base para Limitação relativa e o teorema de Kato-Rellich.
