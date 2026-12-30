# Curvas singulares e gênero geométrico

Curvas planas singulares têm gênero aritmético fixado pelo seu grau, mas seu gênero geométrico é menor porque as singularidades consomem gênero. Cada singularidade contribui com um invariante delta que mede o defeito entre o anel local e sua normalização. Subtrair o invariante delta total do gênero aritmético recupera o gênero da normalização lisa, e o número de ramos registra como o ponto singular se separa localmente.

## Definições e hipóteses

Seja $C=V_h(F)\subset\mathbb{P}^2_k$ uma curva plana irredutível e reduzida de grau $d\ge1$ sobre um corpo algebricamente fechado. Seu gênero aritmético é
$$p_a(C)=\frac{(d-1)(d-2)}{2}.$$
Seja $\nu:C^\nu\to C$ a normalização. O gênero geométrico é $g(C)=g(C^\nu)$, o gênero da curva normalizada projetiva lisa.

**Definição.** Em um ponto singular $P\in C$, o invariante delta é
$$\delta_P=\dim_k\bigl(\widetilde{\mathcal{O}}_{C,P}/\mathcal{O}_{C,P}\bigr),$$
onde $\widetilde{\mathcal{O}}_{C,P}$ é a normalização do anel local. Equivalentemente, $2\delta_P$ é a queda na dimensão do espaço vetorial entre o anel local e seu fecho integral. O invariante delta total é $\delta(C)=\sum_{P\in C_{\mathrm{sing}}}\delta_P$, e
$$g(C)=p_a(C)-\delta(C).$$

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva plana projetiva irredutível e reduzida de grau $d$ sobre um corpo algebricamente fechado. Então seu gênero geométrico satisfaz
$$g(C)=\frac{(d-1)(d-2)}{2}-\sum_{P\in C_{\mathrm{sing}}}\delta_P.$$
Em particular, $g(C)\ge0$. Para um ponto singular ordinário de multiplicidade $m$ com $m$ ramos lisos distintos que se intersectam transversalmente, $\delta_P=\binom{m}{2}$. Para um nó com dois ramos transversais, $\delta_P=1$; para uma cúspide ordinária com um ramo e multiplicidade dois, $\delta_P=1$.

**Esboço da demonstração.** A normalização $\nu:C^\nu\to C$ é finita e birracional. Para qualquer feixe coerente sobre $C$, a característica de Euler muda sob normalização pela soma dos defeitos locais $\delta_P$, pois $\nu_*\mathcal{O}_{C^\nu}/\mathcal{O}_C$ é um feixe arranha-céu suportado nos pontos singulares cujo comprimento do talo é $\delta_P$. Assim, $\chi(\mathcal{O}_{C^\nu})=\chi(\mathcal{O}_C)-\sum_P\delta_P$. Como $1-\chi(\mathcal{O}_{C^\nu})=g(C)$ e $1-\chi(\mathcal{O}_C)=p_a(C)$, reorganizando obtém-se $g(C)=p_a(C)-\delta(C)$. Em um ponto ordinário de multiplicidade $m$, os ramos locais são lisos com tangentes distintas, de modo que a normalização tem $m$ ramos e um cálculo direto no anel local completado fornece $\delta_P=m(m-1)/2$. Essa dedução explica por que a complexidade da singularidade reduz o gênero geométrico.

A fórmula é prática: calcule o gênero aritmético a partir do grau, localize todos os pontos singulares, calcule cada invariante delta a partir dos ramos e das multiplicidades de interseção e subtraia.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $C\subset\mathbb{P}^2_k$ uma curva quártica irredutível de grau 4 com exatamente um nó ordinário e nenhuma outra singularidade. Seu gênero aritmético é
$$p_a(C)=\frac{(4-1)(4-2)}{2}=3.$$
Um nó tem dois ramos lisos transversais, então seu invariante delta é $\delta=1$. Logo, o gênero geométrico é $g(C)=3-1=2$. A normalização $C^\nu$ da quártica é uma curva projetiva lisa de gênero dois, e a aplicação de normalização separa os dois ramos do nó em dois pontos distintos de $C^\nu$ situados sobre o nó.

**Contraexemplo.** Uma cúbica plana com uma cúspide $C=V(y^2z-x^3)$ tem gênero aritmético $p_a=(3-1)(3-2)/2=1$. A cúspide tem um ramo e invariante delta $\delta=1$, então $g(C)=1-1=0$. Assim, uma cúbica singular pode ter gênero geométrico zero mesmo tendo grau três, e sua normalização é $\mathbb{P}^1$. Tratar o gênero aritmético como gênero geométrico levaria à conclusão incorreta de que a curva com cúspide é elíptica.

**Erro comum.** Os estudantes frequentemente localizam singularidades apenas em uma carta afim e esquecem os pontos singulares no infinito, que também contribuem com invariantes delta para o total. Outro erro é subtrair o número de pontos singulares em vez da soma de seus invariantes delta: uma singularidade de alta multiplicidade ou uma singularidade com vários ramos pode ter delta maior que um. A fórmula usa o invariante delta, não a contagem de pontos singulares.

## Conceitos relacionados

Esta aula se apoia em gênero, singularidades, normalização e multiplicidade. Ela completa o capítulo de curvas e dá suporte à resolução de singularidades planas e ao estudo de modelos racionais e elípticos.
