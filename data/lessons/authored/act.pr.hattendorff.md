# Teorema de Hattendorff e ortogonalidade das perdas anuais

O teorema de Hattendorff afirma que as variáveis aleatórias de perda alocada anual de um seguro de vida são duas a duas não correlacionadas quando as reservas e os prêmios são estabelecidos com base no prêmio puro (líquido). Consequentemente, a variância da perda total na emissão é igual à soma das variâncias das perdas anuais, sem termos de covariância. O teorema simplifica a análise da variabilidade das reservas, do capital baseado em risco e da perda em múltiplos anos.

## Variância da perda ao longo de dois anos por Hattendorff

Divida a perda total na emissão em componentes de um ano. Para uma apólice em vigor na duração $k$, a perda anual é $D_k=(B-V_{k+1})(q_{x+k}-I_k)$, em que $I_k$ indica o óbito durante o ano $k$. Condicionada à sobrevivência até $k$, $D_k$ tem média zero e variância $q_{x+k}(1-q_{x+k})(B-V_{k+1})^2$. Para uma apólice temporária de dois anos com capital segurado $B$, probabilidades de morte $q_0,q_1$, reservas $V_1$ após o primeiro ano e $V_2=0$ após o segundo ano, Hattendorff fornece $\operatorname{Var}(L_0)=v^2q_0(1-q_0)(B-V_1)^2+v^4p_0q_1(1-q_1)B^2$ com $p_0=1-q_0$.

## Ortogonalidade e variância total das perdas anuais

A ortogonalidade de Hattendorff diz que as perdas alocadas anuais são duas a duas não correlacionadas, de modo que a variância de sua soma é a soma de suas variâncias. Se três componentes de perda anual têm variâncias $1{,}200.50$, 800,25 e 400,10, a variância total é $1{,}200.50+800.25+400.10=2{,}400.85$, sem termos de covariância entre anos. No exemplo de dois anos com $B=100{,}000$, $q_0=0.05$, $q_1=0.06$, $V_1=1{,}000$ e $i=0.05$, o termo do primeiro ano é $v^2(0.05)(0.95)(99{,}000)^2=422{,}265{,}306$ e o termo do segundo ano é $v^4(0.95)(0.06)(0.94)(100{,}000)^2=440{,}803{,}986$, somando $863{,}069{,}292$.

## Variância condicional da perda de um ano

Condicionada a estar vivo no início de um ano de apólice, a variância da perda anual é $v^2q(1-q)(B-V)^2$, em que $B$ é o capital segurado, $V$ é a reserva mantida ao final do ano, $q$ é a probabilidade de morte em um ano e $i$ é a taxa de juros. Com $B=100{,}000$, $V=2{,}000$, $q=0.02$ e $i=0.05$, $v=20/21$ e a variância é $(20/21)^2(0.02)(0.98)(98{,}000)^2=170{,}737{,}778$. Observe que é a reserva ao final do ano $V$, e não a reserva inicial, que determina o valor líquido em risco durante o ano. Hattendorff usa essas variâncias condicionais de forma aditiva ao longo dos anos quando elas são descontadas para a emissão e ponderadas pelas probabilidades de sobrevivência.

## Definição e notação

O teorema de Hattendorff afirma que, sob reservas de prêmio puro (líquido) e o prêmio puro associado, as variáveis aleatórias de perda alocada anual $\Lambda_k$ (descontadas para a emissão) satisfazem $\operatorname{Cov}(\Lambda_j,\Lambda_k)=0$ para $j\ne k$. Portanto, $\operatorname{Var}(L_0)=\sum_k\operatorname{Var}(\Lambda_k)$. Para uma apólice temporária de dois anos, a fórmula é $\operatorname{Var}(L_0)=v^2q_0(1-q_0)(B-V_1)^2+v^4p_0q_1(1-q_1)B^2$. Para um ano de apólice, a variância condicional é $v^2q(1-q)(B-V)^2$. O teorema exige que a recursão da reserva seja válida com prêmios puros e $\mathrm{E}[\Lambda_k]=0$.

## Hipóteses e escopo

- As reservas e os prêmios satisfazem a recursão do prêmio puro com as mesmas hipóteses de mortalidade e juros usadas para definir as perdas anuais.
- A perda anual do ano $k$ é definida condicionalmente à sobrevivência até o início desse ano e usa a reserva na duração seguinte.
- A mortalidade é um indicador binário de óbito com probabilidade $q_{x+k}$ em cada ano de apólice, condicionada à sobrevivência até o início do ano.
- O benefício $B$ e a reserva $V_{k+1}$ são fixos para o ano, de modo que a única aleatoriedade na perda do ano é a ocorrência ou não do óbito.

## Dedução

Condicione à sobrevivência até a duração $k$ e seja $I_k$ o indicador de óbito durante o ano $k$, de modo que $\mathrm{E}[I_k\mid\text{vivo em }k]=q_{x+k}$ e $\operatorname{Var}(I_k\mid\text{vivo em }k)=q_{x+k}(1-q_{x+k})$. A perda do ano $k$ é $D_k=v(B-V_{k+1})(I_k-q_{x+k})$ medida em valores no tempo $k$, com média zero condicionada a estar vivo. Para $j<k$, a propriedade da torre fornece $\mathrm{E}[D_jD_k]=\mathrm{E}[D_j\mathrm{E}[D_k\mid\text{informação em }k]]=0$ porque $\mathrm{E}[D_k\mid\text{vivo em }k]=0$, e o mesmo argumento fornece covariância nula. O desconto para a emissão multiplica $D_k$ por $v^k$ e a sobrevivência até $k$ tem probabilidade ${}_k p_x$, produzindo o fator $v^{2(k+1)}{}_kp_x q_{x+k}(1-q_{x+k})(B-V_{k+1})^2$. Somando em $k$ e usando a covariância nula dois a dois, obtém-se a variância total.

## Exemplo resolvido

Considere uma apólice temporária de dois anos com $B=100{,}000$, $q_0=0.05$, $q_1=0.06$, $V_1=1{,}000$, $V_2=0$ e $i=0.05$, de modo que $v=20/21=0.952381$. O termo de variância do primeiro ano é $v^2(0.05)(0.95)(99{,}000)^2=0.907029(0.0475)(9{,}801{,}000{,}000)=422{,}265{,}306$. O termo do segundo ano é $v^4(0.95)(0.06)(0.94)(100{,}000)^2=0.822702(0.05358)(10^{10})=440{,}803{,}986$. A soma deles é aproximadamente $863{,}069{,}292$. Para o exemplo de um ano com $q=0.02$, $B=100{,}000$ e $V=2{,}000$, $v^2(0.02)(0.98)(98{,}000)^2=170{,}737{,}778$, e somando três variâncias anuais não correlacionadas $1{,}200.50+800.25+400.10$ obtém-se $2{,}400.85$.

## Contraexemplo

A ortogonalidade de Hattendorff depende criticamente da recursão da reserva e do prêmio puro. Se as reservas não forem estabelecidas de modo que a perda anual esperada condicional seja zero, a média de $D_k$ condicionada à sobrevivência é não nula e surgem covariâncias entre anos. Por exemplo, suponha que uma reserva $V_1$ seja escolhida arbitrariamente em vez de pela recursão; então a perda do primeiro ano tem média condicional não nula, e seu produto com a perda do segundo ano deixa de se anular pela propriedade da torre. De modo semelhante, se a apólice tiver cancelamentos que dependam dos retornos passados de investimento, as perdas anuais ficam condicionalmente correlacionadas pelo ambiente econômico compartilhado e a fórmula simples da soma das variâncias falha.

## Erro comum

Um erro comum é somar desvios padrão em vez de variâncias, ou incluir termos cruzados de valores atuais atuariais que já estão descontados de forma inconsistente. Outro erro é esquecer o fator de sobrevivência ${}_k p_x$ e a potência de desconto $v^{2(k+1)}$ nas fórmulas de múltiplos anos; para o segundo ano, a variância deve ser multiplicada pela probabilidade de sobreviver ao primeiro ano e pelo quadrado do fator de desconto de dois anos. Os estudantes também costumam calcular $(B-V)^2$ usando a reserva no início do ano em vez de $V_{k+1}$ no final; o valor líquido em risco ao longo do ano depende da reserva mantida ao final.

## Conceitos relacionados

Esta aula se baseia em Relações recursivas de reservas e valor líquido em risco e em Variância e covariância de variáveis aleatórias. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
