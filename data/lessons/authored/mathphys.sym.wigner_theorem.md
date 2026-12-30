# Teorema de Wigner sobre transformações de simetria

Na mecânica quântica, as probabilidades de transição observáveis entre estados puros dependem apenas do módulo ao quadrado $|\langle \phi, \psi \rangle|^2$ de raios unitários no espaço de Hilbert projetivo $\mathbb{P}(\mathcal{H})$, nunca de fases globais. Uma simetria física é, portanto, qualquer bijeção de raios que preserve todas as probabilidades de transição. O teorema de Wigner prova que essa invariância puramente probabilística força uma notável rigidez algébrica: toda simetria de raios se eleva a uma aplicação em $\mathcal{H}$ que é ou linear e unitária, ou antilinear e antiunitária, determinada de forma única a menos de um fator de fase global.

## Espaço de raios e simetrias de probabilidade de transição

Seja $\mathbb{P}(\mathcal{H}) = \{[\psi] : \psi \in \mathcal{H}\setminus\{0\}\}$ o espaço de raios de estados puros, munido da probabilidade de transição $P([\phi], [\psi]) = \frac{|\langle \phi, \psi \rangle|^2}{\|\phi\|^2\|\psi\|^2}$. Como $P$ é invariante sob a multiplicação de vetores por fases unitárias $e^{i\theta}$, uma transformação de simetria $T \colon \mathbb{P}(\mathcal{H}) \to \mathbb{P}(\mathcal{H})$ precisa apenas satisfazer $P(T[\phi], T[\psi]) = P([\phi], [\psi])$ sem qualquer hipótese a priori de linearidade ou continuidade.

## Realizações unitárias versus antiunitárias

Um operador $U \colon \mathcal{H} \to \mathcal{H}$ é **unitário** se é sobrejetor, linear sobre $\mathbb{C}$ e satisfaz $\langle U\phi, U\psi \rangle = \langle \phi, \psi \rangle$; é **antiunitário** se é sobrejetor, conjugado-linear ($U(\alpha\phi + \beta\psi) = \bar{\alpha}U\phi + \bar{\beta}U\psi$) e satisfaz $\langle U\phi, U\psi \rangle = \overline{\langle \phi, \psi \rangle} = \langle \psi, \phi \rangle$. Ambos preservam $|\langle U\phi, U\psi \rangle|^2 = |\langle \phi, \psi \rangle|^2$. Grupos de simetria contínuos conectados à identidade devem ser unitários, pois o quadrado de qualquer operador antiunitário é unitário, enquanto simetrias discretas como a reversão temporal $\Theta$ exigem antiunitaridade para manter as energias positivas.

## Ambiguidade de fase e invariantes de Bargmann

Se $U$ e $V$ implementam a mesma simetria de raios $T$ ($[U\psi] = [V\psi]$ para todo $\psi \neq 0$), então $U = e^{i\alpha}V$ para uma única fase constante $e^{i\alpha} \in \mathrm{U}(1)$ independente de $\psi$. Um diagnóstico claro que distingue elevações unitárias de antiunitárias é o **invariante de Bargmann** de três raios $\Delta_3(\psi_1, \psi_2, \psi_3) = \langle \psi_1, \psi_2 \rangle\langle \psi_2, \psi_3 \rangle\langle \psi_3, \psi_1 \rangle$: aplicações unitárias preservam $\Delta_3$, enquanto aplicações antiunitárias levam $\Delta_3$ ao seu conjugado complexo $\overline{\Delta_3}$.

## Definição

Seja $\mathcal{H}$ um espaço de Hilbert complexo. Uma bijeção $T \colon \mathbb{P}(\mathcal{H}) \to \mathbb{P}(\mathcal{H})$ é uma **simetria de Wigner** se $P(T[\phi], T[\psi]) = P([\phi], [\psi])$ para todos $[\phi], [\psi] \in \mathbb{P}(\mathcal{H})$. Uma aplicação sobrejetora $U \colon \mathcal{H} \to \mathcal{H}$ é um **representante vetorial** de $T$ se $T[\psi] = [U\psi]$ para todo $\psi \neq 0$.

## Teorema

**Teorema de Wigner.** Seja $T \colon \mathbb{P}(\mathcal{H}) \to \mathbb{P}(\mathcal{H})$ uma simetria de Wigner em um espaço de Hilbert complexo $\mathcal{H}$. Então existe um representante vetorial $U \colon \mathcal{H} \to \mathcal{H}$ de $T$ que é unitário ou antiunitário. Além disso, quaisquer dois representantes tais diferem por um fator de fase constante: $V = e^{i\alpha}U$ para algum $\alpha \in \mathbb{R}$.

## Demonstração

Escolha uma base ortonormal $\{e_k\}_{k \in I}$ de $\mathcal{H}$ (supondo $\dim \mathcal{H} \ge 2$; o caso $\dim \mathcal{H} = 1$ é trivial). Como $T$ preserva $P = 0$, as imagens $T[e_k]$ são raios mutuamente ortogonais. Escolha um vetor unitário $f_1 \in T[e_1]$. Para cada $k \neq 1$, considere a superposição $w_k = \frac{1}{\sqrt{2}}(e_1 + e_k)$ e escolha um vetor unitário $g_k \in T[w_k]$. Como $P(T[e_1], T[w_k]) = P([e_1], [w_k]) = 1/2$ e $P(T[e_j], T[w_k]) = 0$ para $j \notin \{1, k\}$, girar $g_k$ por uma fase fixa $\langle f_1, g_k \rangle = \frac{1}{\sqrt{2}}$ e define um único vetor unitário $f_k \in T[e_k]$ tal que $g_k = \frac{1}{\sqrt{2}}(f_1 + f_k)$.

Agora tome qualquer vetor unitário $\psi = \sum_k c_k e_k$ com $c_1 \neq 0$ (reescale $\psi$ de modo que $c_1 > 0$). Escolha $U\psi \in T[\psi]$ com $\langle f_1, U\psi \rangle = c_1 > 0$ e expanda $U\psi = \sum_k d_k f_k$ onde $d_1 = c_1$ e $|d_k| = |c_k|$ a partir de $P(T[e_k], T[\psi]) = |c_k|^2$. Igualar as probabilidades de transição em relação a $w_k$ fornece $|c_1 + c_k|^2 = |d_1 + d_k|^2$, o que, com $d_1 = c_1 > 0$ e $|d_k| = |c_k|$, força $\operatorname{Re}(d_k) = \operatorname{Re}(c_k)$, logo $d_k = c_k$ ou $d_k = \bar{c}_k$.

Verifique as fases relativas em relação a $v_{jk} = \frac{1}{\sqrt{2}}(e_j + i e_k)$ (ou $e_1 + ie_k$): a condição $|c_1 - ic_k|^2 = |\langle f_1 + i\sigma f_k, U\psi \rangle|^2$ fixa um único sinal $\sigma \in \{+1, -1\}$ uniformemente para todos os $k$ e todos os $\psi$. Se $\sigma = +1$, então $d_k = c_k$ em toda parte e $U$ é unitário; se $\sigma = -1$, então $d_k = \bar{c}_k$ em toda parte e $U$ é antiunitário. Por fim, se $V$ também representa $T$, então $U^{-1}V$ preserva cada raio, de modo que $U^{-1}V(e_j) = \lambda_j e_j$ e $U^{-1}V(e_1 + e_j) = \mu(e_1 + e_j)$ força $\lambda_j = \lambda_1 = e^{i\alpha}$ para todo $j$.

## Exemplo resolvido

Considere $\mathcal{H} = \mathbb{C}^2$ com vetores unitários $\psi_1 = (1, 0)^T$, $\psi_2 = \frac{1}{\sqrt{2}}(1, 1)^T$ e $\psi_3 = \frac{1}{\sqrt{2}}(1, i)^T$. Calcule seu invariante de Bargmann:
$$\Delta_3 = \langle \psi_1, \psi_2 \rangle\langle \psi_2, \psi_3 \rangle\langle \psi_3, \psi_1 \rangle = \left(\frac{1}{\sqrt{2}}\right)\left(\frac{1 + i}{2}\right)\left(\frac{1}{\sqrt{2}}\right) = \frac{1 + i}{4}.$$
Sob a simetria antiunitária de conjugação complexa $K(z_1, z_2)^T = (\bar{z}_1, \bar{z}_2)^T$, as imagens são $\psi_1' = (1, 0)^T$, $\psi_2' = \frac{1}{\sqrt{2}}(1, 1)^T$ e $\psi_3' = \frac{1}{\sqrt{2}}(1, -i)^T$. Suas probabilidades de transição coincidem identicamente ($1/2$, $1/2$, $1/2$), mas $\Delta_3' = \frac{1 - i}{4} = \overline{\Delta_3}$, provando que $K$ não pode ser representada por nenhuma matriz unitária.

## Contraexemplo

A sobrejetividade de $T$ em $\mathbb{P}(\mathcal{H})$ é necessária para que $U$ seja unitário/antiunitário e não meramente uma isometria. Em $\mathcal{H} = \ell^2(\mathbb{N})$, o deslocamento unilateral à direita $S(x_1, x_2, \dots) = (0, x_1, x_2, \dots)$ satisfaz $|\langle S\phi, S\psi \rangle|^2 = |\langle \phi, \psi \rangle|^2$ para todos os vetores, de modo que induz uma aplicação injetora que preserva probabilidades sobre os raios; no entanto, $T$ não atinge o raio $[e_1]$ e $S$ não é unitário ($SS^{*} \neq I$). Do mesmo modo, restringir os escalares complexos a um espaço de Hilbert real bidimensional faz falhar a unicidade da estrutura de fase.

### Erro comum

Os estudantes às vezes afirmam que o teorema de Wigner implica que toda simetria quântica é unitária, esquecendo o ramo antiunitário. A reversão temporal $\Theta$ deve satisfazer $\Theta H \Theta^{-1} = H$ enquanto inverte $t \mapsto -t$ em $e^{-itH}$, o que exige $\Theta(iH)\Theta^{-1} = -iH$; um operador unitário forçaria $\Theta H \Theta^{-1} = -H$ e inverteria o espectro de energia para que fosse ilimitado inferiormente!

## Conceitos relacionados

Esta aula se baseia nos axiomas de Dirac-von Neumann do espaço de Hilbert da mecânica quântica. Ela fornece a base para Representações projetivas e extensões centrais e Simetrias de paridade, conjugação de carga e reversão temporal.
