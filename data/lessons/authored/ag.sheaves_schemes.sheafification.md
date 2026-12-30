# Feixes e esquemas: sheafificação

A sheafificação transforma qualquer pré-feixe em um feixe sem alterar seus talos. Ela é o adjunto à esquerda da inclusão dos feixes nos pré-feixes, de modo que é a maneira universal de impor o axioma de colagem. A construção via germes compatíveis é explícita e preserva limites finitos, o que torna a sheafificação compatível com núcleos e transforma pré-feixes constantes em feixes constantes que carregam seções localmente constantes.

## Definições e hipóteses

Seja $\mathcal{F}$ um pré-feixe sobre um espaço topológico $X$. Sua sheafificação é um feixe $\mathcal{F}^\#$ juntamente com um morfismo de pré-feixes $\eta:\mathcal{F}\to\mathcal{F}^\#$ satisfazendo a propriedade universal: para todo feixe $\mathcal{G}$, a pré-composição com $\eta$ dá uma bijeção
$$\operatorname{Hom}_{\mathrm{Sh}}(\mathcal{F}^\#,\mathcal{G})\cong\operatorname{Hom}_{\mathrm{PSh}}(\mathcal{F},\mathcal{G}).$$

**Definição.** A construção mais define
$$\mathcal{F}^+(U)=\left\{\text{famílias compatíveis }(s_x)_{x\in U},\, s_x\in\mathcal{F}_x\text{ localmente representadas}\right\}/\sim,$$
onde uma família é localmente representada quando todo ponto $x\in U$ tem uma vizinhança $V\subset U$ e uma seção $s\in\mathcal{F}(V)$ com $s_y=s_y$ em todos os $y\in V$. Define-se $\mathcal{F}^\#=(\mathcal{F}^+)^+$, e para muitos pré-feixes um único passo mais já é suficiente. A aplicação $\eta$ envia uma seção sobre $U$ à família de seus germes.

## Teorema e demonstração

**Teorema.** Seja $\mathcal{F}$ um pré-feixe sobre $X$. Então:
1. $\mathcal{F}^\#$ é um feixe e a aplicação unidade $\eta:\mathcal{F}\to\mathcal{F}^\#$ induz uma bijeção em cada talo: $(\mathcal{F}^\#)_x\cong\mathcal{F}_x$.
2. Dois pré-feixes com os mesmos talos têm sheafificações isomorfas.
3. A sheafificação é exata: preserva limites finitos e todos os colimites de pré-feixes de grupos abelianos, e a sheafificação de um pré-feixe constante com valor em um conjunto ou grupo $A$ é o feixe constante de funções localmente constantes com valores em $A$.
4. $\mathcal{F}$ já é um feixe se e somente se $\eta:\mathcal{F}\to\mathcal{F}^\#$ é um isomorfismo.

**Esboço da demonstração.** A localidade e a colagem de $\mathcal{F}^\#$ seguem verificando famílias de germes locais compatíveis em coberturas: uma família de germes determina suas seções representantes localmente e as coberturas colam porque seções que coincidem nas interseções colam na construção mais. Para o talo, um germe de $\mathcal{F}^\#$ é representado por uma seção sobre uma vizinhança, que é localmente uma família compatível de germes de $\mathcal{F}$; restringindo em torno do ponto extrai-se um único germe de $\mathcal{F}$, e as duas direções são inversas. A exatidão segue porque os colimites filtrados que calculam os talos são exatos e os núcleos de feixes são calculados seção a seção; os colimites no nível dos feixes são colimites de pré-feixes sheafificados. Para a propriedade universal, uma aplicação de pré-feixes $\mathcal{F}\to\mathcal{G}$ com $\mathcal{G}$ um feixe envia famílias compatíveis de germes a famílias compatíveis de germes em $\mathcal{G}$ que colam de modo único. Essa derivação explica por que a sheafificação é a identidade sobre feixes e invisível sobre os talos.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** No espaço discreto de dois pontos $X=\{p,q\}$, tome o pré-feixe constante $\mathcal{F}(U)=A$ para todo aberto não vazio $U$ com restrições identidade. Seus talos são $\mathcal{F}_p=A$ e $\mathcal{F}_q=A$. A sheafificação $\mathcal{F}^\#$ é o feixe constante de funções localmente constantes sobre $X$ com valores em $A$, que é o feixe produto $A\times A$. Se $A$ é um conjunto com $k$ elementos, então $|\mathcal{F}^\#(X)|=k^2$. Por exemplo, com $k=3$ o número de seções globais sheafificadas é 9, enquanto o pré-feixe original tinha apenas 3 seções globais.

**Contraexemplo.** A sheafificação não preserva em geral o número de seções globais; ela preserva apenas os talos. O pré-feixe constante $A$ sobre o espaço discreto de dois pontos tem $k$ seções globais, enquanto sua sheafificação tem $k^2$ seções globais. Assim, um pré-feixe e sua sheafificação podem diferir sobre os abertos mesmo que seus talos e dados locais coincidam. De modo análogo, a aplicação $\mathcal{F}(U)\to\mathcal{F}^\#(U)$ não precisa ser sobrejetora sobre toda seção sheafificada; uma seção sheafificada pode ser apenas localmente representada.

**Erro comum.** Os estudantes às vezes pensam que a sheafificação apaga seções ou altera talos para impor a colagem. Ela nunca altera nenhum talo, e injeta as seções do pré-feixe de modo compatível com a localidade; ela acrescenta as famílias coladas que estavam faltando. Além disso, a sheafificação não é o mesmo que tomar seções globais: a sheafificação de um pré-feixe constante sobre um espaço conexo tem seções globais iguais ao valor constante, e não todas as funções com valores nele.

## Conceitos relacionados

Esta aula se apoia em pré-feixes, feixes e talos. Ela prepara espaços anelados, feixes coerentes, núcleos e conúcleos de feixes e cohomologia de feixes.
