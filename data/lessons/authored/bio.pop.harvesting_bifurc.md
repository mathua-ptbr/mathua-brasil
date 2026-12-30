# Colheita, rendimento máximo sustentável e tipping de nó-sela

A colheita sustentável remove indivíduos a uma taxa que a população consegue repor. Um estoque logístico tem um rendimento máximo sustentável em biomassa intermediária, e a colheita acima desse máximo destrói ambos os equilíbrios positivos em uma bifurcação de nó-sela. Esta aula deriva a curva de rendimento, a biomassa de equilíbrio sob colheita constante e o esforço que atinge o rendimento máximo.

## Hipóteses do modelo

Use o estoque logístico $dN/dt = rN(1-N/K)$ com $r>0$ e $K>0$. A colheita de rendimento constante remove $H \ge 0$ indivíduos por unidade de tempo, dando $dN/dt = rN(1-N/K)-H$. A colheita de esforço constante remove $qEN$ onde $q>0$ é a capturabilidade e $E \ge 0$ é o esforço. A população é fechada e nenhuma estrutura etária ou estocasticidade é modelada.

## Colheita de rendimento constante e equação de equilíbrio

Com colheita constante o modelo é $dN/dt = rN(1-N/K)-H$. Os equilíbrios satisfazem $\frac{r}{K}N^2 - rN + H = 0$ após multiplicar por $-K$. O discriminante é $r^2 - 4rH/K = r^2(1-4H/(rK))$. Equilíbrios positivos existem quando $0 \le H < rK/4$. A raiz maior é $N_+ = \frac{K}{2}\left(1+\sqrt{1-\frac{4H}{rK}}\right)$ e a raiz menor é $N_- = \frac{K}{2}\left(1-\sqrt{1-\frac{4H}{rK}}\right)$. Em $H=0$ as raízes são $K$ e 0. O equilíbrio superior é estável e o inferior é instável porque a parábola abre para baixo na direção do crescimento.

## Dedução

### Rendimento máximo sustentável

O rendimento $H(N)=rN(1-N/K)$ é uma parábola com concavidade para baixo em $N$ com máximo em $N=K/2$. Substituindo, obtém-se $MSY = r\frac{K}{2}\left(1-\frac{1}{2}\right)=rK/4$. Este é o maior rendimento constante compatível com um equilíbrio positivo. Em $H=MSY$ os dois equilíbrios se fundem em $N=K/2$. Para $0<H<MSY$ há dois equilíbrios positivos e o estável fica acima de $K/2$. Colher em $MSY$ não deixa margem: qualquer flutuação ambiental ou atraso que empurre o estoque abaixo de $K/2$ causa declínio porque a raiz instável coincide com a raiz estável na bifurcação.

## Tipping de nó-sela e esforço

Os equilíbrios satisfazem $rN(1-N/K)=H$. Na colheita crítica $H_c=rK/4$ as duas raízes positivas se fundem e desaparecem. Esta é uma bifurcação de nó-sela: para $H>H_c$, $dN/dt<0$ para todo $N\ge 0$ e o estoque colapsa a zero. No modelo de esforço de Schaefer a colheita é $qEN$ e o equilíbrio satisfaz $rN(1-N/K)=qEN$. O equilíbrio não nulo é $N^*=K(1-qE/r)$ quando $qE<r$. O rendimento é $Y(E)=qE K(1-qE/r)$, uma parábola maximizada quando $qE=r/2$, logo $E_{MSY}=r/(2q)$. Esforço acima de $2E_{MSY}$ cruza para o ramo instável e leva o estoque a zero.

## Exemplo resolvido

Seja $r=0.5$ por ano e $K=1000$. Então $MSY=rK/4=0.5\cdot 1000/4=125$ indivíduos por ano. Se a colheita é 75 por cento do MSY, então $H=93.75$ e $4H/(rK)=375/500=0.75$, logo $N_+=500(1+\sqrt{0.25})=500(1.5)=750$. O equilíbrio instável inferior é $N_-=500(0.5)=250$. Com capturabilidade $q=0.01$ por unidade de esforço, o esforço no rendimento máximo é $E_{MSY}=r/(2q)=0.5/(0.02)=25$ unidades de esforço.

## Contraexemplo e limitações

A análise quadrática falha se a colheita é proporcional a $N$ em vez de constante, porque então $N=0$ permanece um equilíbrio e o colapso é assintótico em vez de um nó-sela em um estoque positivo. Também assume que $r$ e $K$ são conhecidos e constantes; em um ambiente estocástico a colheita segura efetiva fica abaixo do $MSY$. Aplicar $N_+=K/2(1+\sqrt{1-4H/(rK)})$ com $H>rK/4$ produz a raiz quadrada de um número negativo, o que sinaliza extinção em vez de um equilíbrio complexo.

### Erro comum

Os estudantes frequentemente reportam $MSY=rK/2$ substituindo $N=K$ ou derivando em relação à variável errada. Outro erro é acreditar que o equilíbrio inferior $N_-$ é um refúgio; ele é instável, então um estoque empurrado abaixo dele continua a colapsar. Por fim, confundir colheita de rendimento constante com colheita de esforço constante leva à fórmula de esforço errada: esforço constante dá $N^*=K(1-qE/r)$ enquanto rendimento constante resolve uma equação quadrática em $N$.

## Conceitos relacionados

Esta aula se baseia no crescimento logístico e em bifurcações unidimensionais. Ela leva a surtos de lagarta-do-abeto, manejo de colheita e efeito Allee.
