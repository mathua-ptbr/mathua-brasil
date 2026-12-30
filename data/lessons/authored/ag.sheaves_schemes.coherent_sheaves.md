# Feixes coerentes

Feixes coerentes são os feixes de módulos que se comportam localmente como fibrados vetoriais de posto finito e admitem apresentações finitas por módulos livres. Sobre um esquema afim, a categoria dos feixes quase-coerentes é equivalente aos módulos sobre o anel de coordenadas, e a coerência corresponde à apresentação finita. Feixes coerentes incluem fibrados de retas, feixes de ideais de subesquemas fechados e feixes de torção, de modo que são os coeficientes naturais para a geometria algébrica.

## Definições e hipóteses

Seja $(X,\mathcal{O}_X)$ um esquema. Um feixe de $\mathcal{O}_X$-módulos $\mathcal{F}$ é quase-coerente se todo ponto possui uma vizinhança aberta afim $U=\operatorname{Spec}A$ tal que $\mathcal{F}|_U$ é isomorfo ao feixe $\widetilde{M}$ associado a um $A$-módulo $M$. Ele é coerente se todo ponto possui tal vizinhança com $M$ um $A$-módulo finitamente apresentado e, além disso, o núcleo de qualquer aplicação entre feixes coerentes é coerente. Quando $A$ é noetheriano, um $A$-módulo é coerente precisamente quando é finitamente gerado.

**Definição.** Sobre um esquema afim $\operatorname{Spec}A$, o funtor das seções globais $\mathcal{F}\mapsto\Gamma(X,\mathcal{F})$ dá uma equivalência entre feixes quase-coerentes e $A$-módulos, com inverso $M\mapsto\widetilde{M}$. Um fibrado de retas ou feixe invertível é um feixe localmente livre de posto um, correspondendo localmente a módulos livres $A$ com funções de transição, e $\mathcal{O}_X(D)$ é o fibrado de retas associado a um divisor de Cartier. O feixe de ideais $\mathcal{I}_Y\subset\mathcal{O}_X$ de um subesquema fechado $Y\subset X$ é um feixe coerente quando o feixe de estruturas quociente é coerente.

## Teorema e demonstração

**Teorema.** Seja $X$ um esquema.
1. Para um esquema afim $X=\operatorname{Spec}A$, o funtor $\mathcal{F}\mapsto\Gamma(X,\mathcal{F})$ é uma equivalência dos feixes quase-coerentes para os $A$-módulos, preservando núcleos, conúcleos e somas diretas; sob essa equivalência, feixes coerentes correspondem a $A$-módulos finitamente apresentados quando $A$ é noetheriano.
2. Sobre um esquema projetivo $X$ sobre um corpo, feixes coerentes têm grupos de cohomologia de dimensão finita $H^i(X,\mathcal{F})$, e a característica de Euler é aditiva em sequências exatas curtas.
3. Sobre $\mathbb{P}^1_k$, um feixe coerente que é soma direta de fibrados de retas $\mathcal{O}(a)\oplus\mathcal{O}(b)$ tem seções globais de dimensão $(a+1)_+ +(b+1)_+$, onde $(n+1)_+=\max(n+1,0)$.
4. Um feixe de ideais $\mathcal{I}_Y$ se encaixa na sequência exata $0\to\mathcal{I}_Y\to\mathcal{O}_X\to\mathcal{O}_Y\to0$.

**Esboço da demonstração.** Para $X$ afim, o talo de $\widetilde M$ em $\mathfrak{p}$ é $M_{\mathfrak{p}}$, e as propriedades de feixe decorrem da localização de módulos sobre abertos principais; a equivalência decorre do fato de que morfismos de feixes quase-coerentes são determinados nas seções globais, com a localização recuperando os dados locais. A apresentação finita é local e detecta a exatidão de sequências de módulos. Sobre o espaço projetivo, a cohomologia de fibrados de retas torcidos é calculada nas cartas afins padrão por meio de um complexo de Čech finito com polinômios homogêneos, dando $H^0(\mathbb{P}^1,\mathcal{O}(n))$ de dimensão $n+1$ para $n\ge0$ e zero para $n<0$. Somas diretas decompõem a cohomologia aditivamente. A sequência de ideais é a versão em feixes da aplicação quociente do anel de coordenadas para o anel de coordenadas do subesquema fechado. Essa derivação explica por que feixes coerentes sobre esquemas afins são álgebra linear e sobre esquemas projetivos se reduzem a computações finitas.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre a reta projetiva $\mathbb{P}^1_k$, tome o feixe coerente $\mathcal{F}=\mathcal{O}(2)\oplus\mathcal{O}(-1)$. Suas seções globais vêm apenas da primeira parcela, pois $\mathcal{O}(-1)$ não tem seções globais não nulas. Como $h^0(\mathbb{P}^1,\mathcal{O}(2))=2+1=3$ e $h^0(\mathcal{O}(-1))=0$, obtemos $h^0(\mathbb{P}^1,\mathcal{F})=3+0=3$. Na família de geradores, os dois torcidos $a,b\ge0$ dão dimensão $a+b+2$, e o caso de torcido negativo se anula para a parcela negativa.

**Contraexemplo.** A classe dos feixes coerentes é maior que a classe dos feixes localmente livres. Sobre $\mathbb{A}^1_k$, o feixe arranha-céu $k_0=i_{0*}k$ com suporte na origem se encaixa na sequência exata
$$0\to\mathcal{O}_{\mathbb{A}^1}(-0)\to\mathcal{O}_{\mathbb{A}^1}\to i_{0*}k\to0,$$
e é coerente porque é um módulo finito $k[x]/(x)$ sobre a reta afim. Ele não é localmente livre na origem porque seu talo $k[x]_{(x)}/(x)$ é anulado por $x$ e não é um módulo livre sobre o anel local. Assim, a coerência permite feixes de torção e feixes de ideais, não apenas fibrados vetoriais.

**Erro comum.** Um estudante pode tratar todo feixe coerente como um fibrado vetorial e esperar que todas as localizações sejam livres. Feixes coerentes incluem feixes de torção com suporte em subesquemas fechados e feixes de ideais de subvariedades fechadas, cujos talos têm anulador não nulo. Reciprocamente, uma soma direta infinita de fibrados de retas ou um feixe com seções infinitamente geradas falha em ser coerente, de modo que se deve verificar a geração finita ou a apresentação finita localmente.

## Conceitos relacionados

Esta aula se apoia em esquemas, feixes e módulos. Ela conduz à cohomologia de feixes, à dualidade de Serre, aos fibrados de retas de divisores e à teoria da interseção com coeficientes em feixes.
