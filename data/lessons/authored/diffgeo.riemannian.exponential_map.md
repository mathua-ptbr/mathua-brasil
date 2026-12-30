# Aplicação exponencial de uma variedade riemanniana

A aplicação exponencial riemanniana envia um vetor tangente ao ponto alcançado no tempo um ao longo da geodésica com essa velocidade inicial. Perto da origem, ela é um difeomorfismo e produz coordenadas normais geodésicas.

## Definição

Sejam $(M,g)$ uma variedade riemanniana e $p\in M$. Para $v\in T_pM$, seja $\gamma_v$ a geodésica maximal com $\gamma_v(0)=p$ e $\gamma_v'(0)=v$. A aplicação exponencial em $p$ é
$$\exp_p(v)=\gamma_v(1)$$
para todo $v$ para o qual $\gamma_v$ está definida em $[0,1]$. Seu domínio é uma vizinhança aberta em forma de estrela de $0\in T_pM$. Em uma variedade completa, $\exp_p$ está definida em todo o $T_pM$. Identificando $T_0(T_pM)$ com $T_pM$, a diferencial satisfaz $d(\exp_p)_0=\mathrm{id}_{T_pM}$.

## Teorema e demonstração

**Teorema.** A aplicação exponencial $\exp_p$ é suave em seu domínio, leva $t\mapsto\exp_p(tv)$ à geodésica com velocidade inicial $v$ e é um difeomorfismo de uma pequena bola em torno de 0 sobre uma vizinhança de $p$. Sua inversa nessa vizinhança define coordenadas normais. Em uma variedade completa, $\exp_p$ está definida em todo o $T_pM$, e o raio de injetividade em $p$ é o supremo dos raios nos quais $\exp_p$ é um difeomorfismo.

**Esboço da demonstração.** A dependência suave das geodésicas em relação aos seus dados iniciais decorre do teorema de EDO aplicado à equação das geodésicas. A curva $t\mapsto\exp_p(tv)=\gamma_v(t)$ é a geodésica com velocidade inicial $v$. Para $v=0$, a geodésica é constante, e a derivada de $\exp_p$ em 0 na direção $v$ é a derivada de $\gamma_{tv}$ em $t=0$, que é $v$; logo $d(\exp_p)_0=id$. O teorema da função inversa então torna $\exp_p$ um difeomorfismo local perto de 0. Em uma variedade completa, as geodésicas existem para todo tempo pelo teorema de Hopf-Rinow, de modo que o domínio é todo o $T_pM$.

## Exemplo resolvido

No espaço euclidiano plano, a geodésica com dados iniciais $(p,v)$ é $\gamma(t)=p+tv$, logo $\exp_p(v)=p+v$. Para $p=(1,2)$ e $v=(3,-1)$, $\exp_p(v)=(4,1)$, cuja distância ao quadrado até a origem é $4^2+1^2=17$. Em uma esfera redonda de raio $R$, um vetor tangente de norma $\pi R/3$ decai para uma corda de comprimento $2R\sin(\pi/6)=R$ entre $p$ e $\exp_p(v)$.

## Contraexemplo

Em $S^2$, a aplicação $\exp_p$ não é injetora globalmente: $\exp_p(v)=\exp_p(v')$ sempre que $v'$ é obtido somando um múltiplo de $2\pi$ ao longo da mesma direção de círculo máximo, e vetores de comprimento $\pi$ em direções opostas ambos são levados ao antípoda. No antípoda, a diferencial de $\exp_p$ é singular. Em variedades completas, $\exp_p$ ainda pode deixar de ser um difeomorfismo global além do lugar de corte.

## Erros comuns

A aplicação exponencial é apenas um difeomorfismo local perto de 0; ela não precisa ser global nem injetora. Além disso, ela é distinta da aplicação exponencial de grupos de Lie em geral: elas coincidem para métricas bi-invariantes em grupos de Lie, mas não para métricas left-invariantes arbitrárias.

## Conceitos relacionados

Baseia-se em geodésicas e no teorema da função inversa. Ela conduz às coordenadas normais, ao lema de Gauss e ao teorema de Hopf-Rinow.
