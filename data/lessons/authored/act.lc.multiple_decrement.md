# Modelos de múltiplos decretos e decretos únicos associados

Modelos de múltiplos decretos acompanham saídas concorrentes como morte, retirada e aposentadoria em uma única tábua. Cada saída tem sua própria probabilidade e força de múltiplos decretos, e a tábua de decreto único associada isola como seria uma saída se todos os outros decretos fossem removidos. Hipóteses de força constante fornecem relações exatas em forma fechada entre as probabilidades de múltiplos decretos e de decreto único associado.

## Probabilidade de múltiplos decretos sob forças constantes

Em um modelo de múltiplos decretos com decretos indexados por $j$, a probabilidade de sobrevivência total ao longo de um ano é $p^{(\tau)}=\exp(-\sum_j\int_0^1\mu_j(x+s)\,ds)$. Se cada força $\mu_j$ é constante ao longo do ano, a sobrevivência total é $\prod_j(1-q'_j)$ onde $q'_j=1-e^{-\mu_j}$ é a probabilidade de decreto único associada. A probabilidade do decreto $i$ durante o ano é $q_i^{(\tau)}=\int_0^1 e^{-Ms}\mu_i\,ds=\frac{\mu_i}{M}(1-e^{-M})$ com $M=\sum_j\mu_j$, porque o decreto ocorre apenas entre aqueles que sobreviveram a todos os outros decretos até aquele instante. Para dois decretos com $q'_d=0,20$ e $q'_w=0,10$, $\mu_d=0,223144$, $\mu_w=0,105361$, $M=0,328504$, a sobrevivência total é 0,72, e a probabilidade de morte por múltiplos decretos é $(0,223144/0,328504)(0,28)=0,190196$.

## Decreto único associado a partir de múltiplos decretos

Dadas as probabilidades de múltiplos decretos $q_d^{(\tau)}$ e $q_w^{(\tau)}$ de uma tábua, as probabilidades de decreto único associadas são recuperadas sob forças constantes. A probabilidade total de decreto é $q^{(\tau)}=q_d^{(\tau)}+q_w^{(\tau)}$ e a sobrevivência total é $1-q^{(\tau)}$ quando a tábua é anual. Como $q_i^{(\tau)}/q^{(\tau)}=\mu_i/M$ e $e^{-M}=1-q^{(\tau)}$, obtemos $e^{-\mu_i}=(e^{-M})^{q_i^{(\tau)}/q^{(\tau)}}=(1-q^{(\tau)})^{q_i^{(\tau)}/q^{(\tau)}}$, logo $q'_i=1-(1-q^{(\tau)})^{q_i^{(\tau)}/q^{(\tau)}}$. Com $q_d^{(\tau)}=0,20$ e $q_w^{(\tau)}=0,10$, $q^{(\tau)}=0,30$, então $q'_d=1-0,70^{0,20/0,30}=1-0,70^{2/3}=0,211626$. O decreto associado é maior que a probabilidade de múltiplos decretos porque, com a retirada removida, mais pessoas permanecem expostas à morte.

## Prêmio líquido de seguro temporário de um ano no modelo de múltiplos decretos

As probabilidades de múltiplos decretos alimentam diretamente os valores de seguro. Por exemplo, um seguro temporário de um ano que paga $B$ no fim do ano por morte usa a probabilidade de morte por múltiplos decretos $q_d^{(\tau)}$ em vez da associada $q'_d$, porque a apólice paga apenas se a vida permanecer em vigor até a morte. O prêmio único líquido é $B v q_d^{(\tau)}$. Com $B=100.000$, $q'_d=0,20$, $q'_w=0,10$ e $i=0,05$, a probabilidade de morte por múltiplos decretos é $q_d^{(\tau)}=( \mu_d/M)(1-e^{-M})=0,190196$, então o prêmio único líquido é $100.000(20/21)(0,190196)=18.113,91$. Usar $q'_d=0,20$ em vez disso superestimaria o prêmio ao conceder cobertura como se a retirada não removesse vidas.

## Definição e notação

Um modelo de múltiplos decretos com conjunto de decretos $\tau=\{1,\dots,k\}$ tem forças $\mu_j(x+s)\ge0$ e força total $\mu^{(\tau)}=\sum_j\mu_j$. A sobrevivência total ao longo de um ano é $p^{(\tau)}=\exp(-\int_0^1\mu^{(\tau)}(x+s)\,ds)$, e a probabilidade de múltiplos decretos para a causa $i$ é $q_i^{(\tau)}=\int_0^1 {}_s p^{(\tau)}\mu_i(x+s)\,ds$. A probabilidade de decreto único associada para a causa $i$ sob força constante é $q'_i=1-e^{-\int_0^1\mu_i(x+s)ds}$. A tábua de decreto único associada remove todas as causas exceto $i$.

## Hipóteses e escopo

- Os decretos são causas mutuamente exclusivas e exaustivas de saída do estado ativo.
- As forças $\mu_i$ são não negativas e independentes no sentido de um modelo de risco competitivo; a ocorrência de uma causa remove a vida da exposição às outras.
- As fórmulas de força constante assumem que cada $\mu_i$ é constante ao longo do único ano sendo convertido.
- Uma tábua anual de múltiplos decretos satisfaz $0\le q_i^{(\tau)}\le1$ e $\sum_iq_i^{(\tau)}\le1$ de modo que $p^{(\tau)}=1-\sum_iq_i^{(\tau)}\ge0$.

## Dedução

Com forças constantes $\mu_j$, a sobrevivência total até o tempo $s$ é $e^{-Ms}$ onde $M=\sum_j\mu_j$. A probabilidade do decreto $i$ durante o ano é a integral sobre a densidade de sobrevivência até $s$ vezes o risco específico da causa $\mu_i$: $q_i^{(\tau)}=\int_0^1e^{-Ms}\mu_i\,ds=(\mu_i/M)(1-e^{-M})$. A sobrevivência total é $p^{(\tau)}=e^{-M}=1-\sum_iq_i^{(\tau)}$. Dividindo a probabilidade da causa pela probabilidade total de decreto obtemos $q_i^{(\tau)}/(1-p^{(\tau)})=\mu_i/M$, então $\mu_i=M q_i^{(\tau)}/(1-p^{(\tau)})$ e $q'_i=1-e^{-\mu_i}=1-(p^{(\tau)})^{q_i^{(\tau)}/(1-p^{(\tau)})}$. Com dois decretos isso fornece a fórmula associada em termos de $q_d^{(\tau)}$ e $q_w^{(\tau)}$.

## Exemplo resolvido

Tome as probabilidades de decreto único associadas $q'_d=0,20$ para morte e $q'_w=0,10$ para retirada. Então $\mu_d=-\ln(0,80)=0,223144$, $\mu_w=-\ln(0,90)=0,105361$ e $M=0,328504$. A sobrevivência total é $e^{-M}=0,720000=0,80(0,90)$. A probabilidade de morte por múltiplos decretos é $(\mu_d/M)(1-0,72)=(0,223144/0,328504)(0,28)=0,190196$, e a probabilidade de retirada por múltiplos decretos é $(\mu_w/M)(0,28)=0,089804$, então sua soma é 0,28. Inversamente, dada a tábua de múltiplos decretos $q_d^{(\tau)}=0,190196$ e $q_w^{(\tau)}=0,089804$ com total $q^{(\tau)}=0,28$, a probabilidade de morte associada é $q'_d=1-0,72^{0,190196/0,28}=1-0,72^{0,679271}=1-0,800000=0,200000$, recuperando o valor inicial.

## Contraexemplo

Tratar uma probabilidade de múltiplos decretos como probabilidade de decreto único associada superestima os prêmios de seguro. No exemplo com $q_d^{(\tau)}=0,190196$ e $q_w^{(\tau)}=0,089804$, usar $q_d^{(\tau)}$ diretamente como $q'_d$ deixaria a probabilidade de morte em 0,190196 quando a verdadeira probabilidade de morte associada é 0,200000. A outra direção também falha: usar $q'_d=0,20$ diretamente em um prêmio de seguro de um ano para um contrato onde a retirada é permitida superestima a probabilidade de sinistro por morte porque alguns segurados se retiram antes de poderem morrer. Outra falha é assumir que as forças são aditivas em probabilidade em vez de em risco; $q^{(\tau)}\ne q'_d+q'_w$ em geral, como $0,28\ne0,20+0,10$ no exemplo.

## Erro comum

Um erro comum é somar ou subtrair probabilidades de tábuas diferentes, por exemplo inserir $q'_d=0,20$ e $q'_w=0,10$ em um cálculo de prêmio como se a probabilidade de morte por múltiplos decretos fosse 0,20. O valor correto de múltiplos decretos 0,190196 é menor porque algumas mortes são impedidas pela retirada. Outro erro frequente é esquecer a razão dos expoentes ao converter uma tábua de múltiplos decretos para decretos únicos associados; escrever $q'_d=1-p^{(\tau)}\,q_d^{(\tau)}/q^{(\tau)}$ ou usar uma proporção linear ignora a relação exponencial de sobrevivência. Por fim, as fórmulas de força constante se aplicam a probabilidades anuais apenas quando as forças são de fato constantes ao longo do ano.

## Conceitos relacionados

Esta lição se baseia em Força de mortalidade e integração de risco e em Seguros temporário, dotal puro e dotal. Ela apoia aplicações posteriores de agregação de risco e capital no domínio.
