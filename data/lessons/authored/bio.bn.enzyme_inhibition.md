# Inibição enzimática competitiva e não competitiva

Os inibidores retardam as reações catalisadas por enzimas ao se ligarem à enzima livre ou ao complexo enzima-substrato. Inibidores competitivos ligam-se ao sítio ativo e aumentam a constante de Michaelis aparente sem alterar a velocidade máxima em substrato saturante. Inibidores não competitivos puros ligam-se igualmente bem à enzima livre e ao complexo e reduzem a velocidade máxima sem alterar a constante de Michaelis aparente. Essas assinaturas distinguem os mecanismos de inibição em experimentos cinéticos.

## Hipóteses do modelo

Use o mecanismo de Michaelis-Menten $E+S\rightleftharpoons ES\to E+P$ com enzima total $E_T$, $V_{\max}=k_2E_T$ e $K_m=(k_{-1}+k_2)/k_1$. Um inibidor $I$ com constante de inibição $K_i$ liga-se reversivelmente. Na inibição competitiva $E+I\rightleftharpoons EI$ com constante de dissociação $K_i$, e o complexo $ES$ não pode ligar o inibidor. Na inibição não competitiva pura ocorrem tanto $E+I\rightleftharpoons EI$ quanto $ES+I\rightleftharpoons ESI$ com a mesma constante de dissociação $K_i$, e $ESI$ é cataliticamente inativo. Assume-se a aproximação de quase-estado estacionário para $ES$ e o equilíbrio rápido de ligação do inibidor.

## Inibição competitiva

O inibidor competitivo liga-se à enzima livre, de modo que a enzima total é $E_T=E+ES+EI$. Com $EI=E\cdot I/K_i$, a enzima livre é reduzida pelo fator $1+I/K_i$. A equação do QSSA torna-se $k_1[E][S]=(k_{-1}+k_2)[ES]=(K_m k_1)[ES]$, logo $[ES]=\frac{E_T S}{K_m(1+I/K_i)+S}$. A velocidade é $v=\frac{V_{\max}S}{K_m(1+I/K_i)+S}$. A constante de Michaelis aparente é $K_m^{app}=K_m(1+I/K_i)$ e $V_{\max}$ permanece inalterada. Em substrato saturante o inibidor é superado por competição e a velocidade tende a $V_{\max}$. Com $S$ fixo, a velocidade diminui com $I$ e com $K_i$ menor.

## Dedução

### Inibição não competitiva

Na inibição não competitiva pura, o inibidor liga-se à enzima livre e ao ES com a mesma afinidade, $EI=E\cdot I/K_i$ e $ESI=ES\cdot I/K_i$. A enzima total é $E_T=(E+ES)(1+I/K_i)$, de modo que a quantidade de enzima cataliticamente ativa é efetivamente reduzida pelo fator $1/(1+I/K_i)$. A relação do QSSA entre $E$ e $ES$ permanece inalterada, resultando em $[ES]=\frac{E_T}{1+I/K_i}\cdot\frac{S}{K_m+S}$. A velocidade é $v=\frac{V_{\max}}{1+I/K_i}\cdot\frac{S}{K_m+S}=\frac{V_{\max}S}{(1+I/K_i)(K_m+S)}$. A velocidade máxima aparente é $V_{\max}^{app}=V_{\max}/(1+I/K_i)$, enquanto $K_m$ permanece inalterada. Aumentar o substrato não supera o inibidor, pois a afinidade do substrato pela enzima não é afetada.

## Constantes cinéticas aparentes

A partir das leis de velocidade inibidas, leem-se diretamente as constantes aparentes. Para a inibição competitiva, $K_m^{app}=K_m(1+I/K_i)$ e $V_{\max}^{app}=V_{\max}$. Para a inibição não competitiva, $K_m^{app}=K_m$ e $V_{\max}^{app}=V_{\max}/(1+I/K_i)$. A razão $V_{\max}^{app}/K_m^{app}$ diminui em ambos os casos, de modo que a eficiência catalítica em substrato baixo cai. Um inibidor misto tem constantes de dissociação diferentes para $E$ e $ES$ e altera ambas as constantes aparentes; a inibição não competitiva pura é o caso especial de constantes iguais. Essas fórmulas permitem distinguir os mecanismos medindo a velocidade em várias concentrações de substrato e inibidor e verificando se o substrato elevado restaura $V_{\max}$.

## Exemplo resolvido

Tome $V_{\max}=200$, $K_m=5$, $S=10$, $I=4$ e $K_i=2$. Para a inibição competitiva, $K_m^{app}=5(1+4/2)=5\cdot 3=15$, logo $v=\frac{200\cdot 10}{15+10}=\frac{2000}{25}=80$. Para a inibição não competitiva, $V_{\max}^{app}=200/(1+4/2)=200/3\approx 66,67$, logo $v=\frac{200\cdot 10}{(1+2)(5+10)}=\frac{2000}{45}\approx 44,44$. Em substrato saturante $S=1000$, a velocidade competitiva é $\frac{200\cdot 1000}{15+1000}\approx 197,0$, próxima de $V_{\max}=200$, enquanto a velocidade não competitiva é $\frac{200\cdot 1000}{3\cdot 1005}\approx 66,3$, próxima de $V_{\max}^{app}=66,67$.

## Contraexemplo e limitações

As fórmulas simples de inibição assumem ligação em equilíbrio rápido e que $I$ não é consumido pela ligação, de modo que $I$ deve ser muito maior que a enzima total, ou deve-se usar a concentração de inibidor livre em vez da total. Também assumem mecanismos puros: um inibidor real pode apresentar cinética mista, inativação irreversível de ligação lenta ou inibição por substrato. Com $I=0$, ambas as fórmulas se reduzem a Michaelis-Menten, como esperado; substituir um $I$ negativo ou um $K_i$ negativo é inválido. Por fim, a inibição competitiva só não altera $V_{\max}$ quando a concentração de substrato pode ser aumentada sem limite; com $S$ finito, a velocidade observada em um nível prático de substrato pode ficar bem abaixo de $V_{\max}$.

### Erro comum

Os estudantes frequentemente dizem que a inibição competitiva reduz $V_{\max}$ porque a reação parece mais lenta na concentração de substrato testada. Com $S$ fixo, ambos os inibidores reduzem a velocidade observada, mas apenas o não competitivo reduz a assíntota saturante. Outro erro é usar $K_i$ e $I$ como porcentagens; ambos devem estar nas mesmas unidades de concentração. Por fim, podem escrever o denominador não competitivo como $(K_m+S)(1+I/K_i)$ com um fator extra na frente de $S$, quando a expressão correta divide toda a taxa de Michaelis-Menten por $1+I/K_i$.

## Conceitos relacionados

Esta aula se baseia na cinética de Michaelis-Menten. Ela conduz à regulação de Hill, ao controle metabólico e à modelagem de resposta dose-fármaco.
