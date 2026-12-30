# Modelo de risco individual para carteiras fixas

O modelo de risco individual trata de uma carteira fixa de apólices independentes, cada uma das quais pode gerar no máximo um sinistro durante o período. A apólice $i$ tem probabilidade de sinistro $q_i$ e distribuição do valor do sinistro. Embora o número de apólices seja conhecido e finito, a perda agregada é uma distribuição composta porque o indicador de sinistro de cada apólice é Bernoulli, e não Poisson. O modelo é amplamente utilizado para carteiras pequenas e coberturas de grupo.

## Perda agregada média para riscos individuais homogêneos

No modelo de risco individual homogêneo, $n$ apólices independentes produzem cada uma um sinistro de valor fixo $c$ com probabilidade $q$ e zero com probabilidade $1-q$. Escrevendo $S=\sum_{i=1}^n c I_i$ com indicadores de Bernoulli independentes $I_i$, a perda agregada esperada é $\mathrm{E}[S]=ncq$. Com $n=50$, $q=0,02$ e $c=10.000$, a perda esperada é $50(0,02)(10.000)=10.000$. A contagem de sinistros é binomial com média $nq$ e variância $nq(1-q)$, o que difere de uma contagem de Poisson cuja variância é igual à sua média.

## Variância da perda agregada de riscos individuais homogêneos

A variância da perda agregada homogênea decorre da independência como $\operatorname{Var}(S)=n c^2\operatorname{Var}(I_i)=nq(1-q)c^2$. Com os mesmos valores $n=50$, $q=0,02$ e $c=10.000$, a variância é $50(0,02)(0,98)(10.000)^2=98.000.000$ e o desvio padrão é aproximadamente $9.899,49$. O fator binomial $(1-q)$ reduz a variância em relação a uma aproximação de Poisson $nqc^2$; a redução é importante quando $q$ não é pequeno.

## Perda esperada para duas classes de risco heterogêneas

Para carteiras heterogêneas com duas classes, as perdas esperadas simplesmente se somam entre as classes porque a esperança é linear mesmo quando os valores dos sinistros ou as probabilidades diferem. Se a classe 1 tem $n_1=100$ apólices com probabilidade de sinistro $q_1=0,01$ e sinistro fixo $c_1=5.000$, sua perda esperada é $100(0,01)(5.000)=5.000$. Se a classe 2 tem $n_2=50$ apólices com $q_2=0,04$ e $c_2=2.000$, sua perda esperada é $50(0,04)(2.000)=4.000$. A perda agregada esperada total é $9.000$, e as contribuições das classes podem ser somadas sem independência entre as classes para a média; a independência é necessária para a aditividade da variância.

## Definição e notação

No modelo de risco individual, uma carteira fixa de $n$ apólices tem perda agregada $S=\sum_{i=1}^n c_i I_i$, onde $I_i\in\{0,1\}$ é o indicador de sinistro da apólice $i$ com $\Pr(I_i=1)=q_i$ e $c_i$ é o valor do sinistro. Se as apólices são independentes e homogêneas com probabilidade de sinistro $q$ e sinistro fixo $c$, então $\mathrm{E}[S]=ncq$ e $\operatorname{Var}(S)=nq(1-q)c^2$. Para grupos de apólices heterogêneas, $\mathrm{E}[S]=\sum_i n_iq_ic_i$ por linearidade, e a variância requer a estrutura de covariância entre as apólices; a independência faz as variâncias se somarem.

## Hipóteses e escopo

- O conjunto de apólices é fixo no início do período, de modo que não há número aleatório de apólices como no modelo de risco coletivo.
- Cada apólice produz no máximo um sinistro no período, com indicador de sinistro $I_i$ Bernoulli com probabilidade $q_i$.
- Os valores dos sinistros $c_i$ são fixos e determinísticos, a menos que uma distribuição de severidade separada seja especificada.
- A independência entre as apólices é necessária para a aditividade da variância; a linearidade da esperança por si só não requer independência.

## Dedução

Para uma carteira homogênea, escreva $S=c\sum_{i=1}^n I_i$. Como $I_i$ é Bernoulli com média $q$ e variância $q(1-q)$, a linearidade da esperança dá $\mathrm{E}[S]=c(nq)=ncq$. A independência torna os indicadores não correlacionados, de modo que $\operatorname{Var}(S)=c^2\sum_{i=1}^n\operatorname{Var}(I_i)=nc^2q(1-q)$. Para duas classes com contagens $n_1,n_2$, probabilidades $q_1,q_2$ e sinistros fixos $c_1,c_2$, a perda agregada esperada é $\mathrm{E}[S]=n_1q_1c_1+n_2q_2c_2$; se as duas classes também são independentes, as variâncias se somam como $n_1q_1(1-q_1)c_1^2+n_2q_2(1-q_2)c_2^2$.

## Exemplo resolvido

Considere uma carteira homogênea com $n=50$, $q=0,02$ e $c=10.000$. A perda agregada esperada é $50(0,02)(10.000)=10.000$. A variância é $50(0,02)(0,98)(10.000)^2=98.000.000$, o que dá desvio padrão $\sqrt{98.000.000}=9.899,49$. Agora divida a carteira em classe 1 com $n_1=100$, $q_1=0,01$, $c_1=5.000$ e classe 2 com $n_2=50$, $q_2=0,04$, $c_2=2.000$. As perdas esperadas das classes são $5.000$ e $4.000$, então a perda esperada total é $9.000$. Como verificação, se todas as 150 apólices tivessem a mesma perda esperada por apólice, o total heterogêneo ainda seguiria a linearidade da esperança.

## Contraexemplo

O modelo de risco individual falha se as apólices são positivamente correlacionadas, como quando todas as apólices de uma região estão expostas ao mesmo terremoto. Suponha que 100 apólices tenham cada uma probabilidade de sinistro 0,01 e sinistro $10.000$, mas os sinistros ocorrem todos juntos com probabilidade 0,01 e nenhum caso contrário. Então a perda esperada ainda é $100(0,01)(10.000)=10.000$, coincidindo com a fórmula independente, mas a variância é $(0,01)(0,99)(100\cdot10.000)^2=980.100.000.000$, muito maior que a variância independente $100(0,01)(0,99)(10^8)=9.900.000$. A independência é essencial para a fórmula da variância, e ignorar a correlação pode subestimar drasticamente o capital.

## Erro comum

Um erro comum é usar a variância de Poisson $nc^2q$ em vez da binomial $nc^2q(1-q)$ para uma carteira fixa. As duas diferem pelo fator $(1-q)$, que importa para $q$ grande; para $q=0,2$ a variância de Poisson superestima em 25 por cento. Outro erro é supor que as contagens de sinistros são independentes entre anos ou apólices sem verificar exposições comuns. Por fim, quando as severidades dos sinistros são aleatórias em vez de fixas, a variância também inclui a variância da severidade: $\operatorname{Var}(S)=nq\operatorname{Var}(X)+nq(1-q)(\mathrm{E}[X])^2$, e não apenas a variância binomial da contagem.

## Conceitos relacionados

Esta lição se baseia em Distribuições de frequência e severidade de sinistros e Variância. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
