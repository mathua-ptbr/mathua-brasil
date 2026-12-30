# Taxa central de mortalidade e estimação da exposição

A taxa central de mortalidade mede a mortalidade como óbitos por unidade de exposição média durante um intervalo de idade. Diferentemente da probabilidade anual de morte $q_x$, que condiciona aos indivíduos vivos no início do intervalo, $m_x$ divide os óbitos pelos anos-pessoa em risco. É o estimador natural a partir de dados de exposição populacional ou de segurados e está relacionado a $q_x$ por meio de hipóteses sobre a distribuição dos óbitos ao longo do ano.

## Taxa central de mortalidade a partir de óbitos e exposição

Para um intervalo de idade $[x,x+1)$, seja $d_x$ o número de óbitos e seja a exposição central $E_x$ o total de anos-pessoa vividos pela coorte durante o intervalo. A taxa central de mortalidade é a razão $m_x=d_x/E_x$. Quando a coorte começa com $l_x$ vivos e sob óbitos uniformes a exposição média é $E_x=l_x-d_x/2$, de modo que $m_x=d_x/(l_x-d_x/2)$. Em grandes estudos populacionais, $E_x$ é frequentemente estimado diretamente a partir de censos ou registros administrativos, somando a população do meio do período ou calculando a média das contagens inicial e final, sem supor uma raiz completa da tábua de mortalidade.

## Taxa central de mortalidade a partir de q_x sob DUD

Sob distribuição uniforme de óbitos, substituindo $d_x=l_xq_x$ obtém-se $m_x=l_xq_x/(l_x-l_xq_x/2)=q_x/(1-q_x/2)$. Resolvendo para $q_x$ obtém-se $q_x=2m_x/(2+m_x)=m_x/(1+m_x/2)$. Para mortalidade pequena as duas taxas são próximas, $m_x\approx q_x$, mas para mortalidade elevada $m_x$ pode exceder $q_x$ e pode até exceder um, porque a exposição diminui ao longo do ano. Por exemplo, $q_x=0.20$ dá $m_x=0.20/0.90=0.222222$, e inversamente $m_x=0.222222$ retorna $q_x=2(0.222222)/(2.222222)=0.20$. Em $q_x=0.50$, $m_x=0.50/0.75=0.666667$.

## Erro padrão da taxa central de mortalidade

Como a contagem de óbitos é aproximadamente Poisson condicionada à exposição, a variância de $d_x$ é aproximada por $d_x$ e a taxa central estimada $\hat m_x=d_x/E_x$ tem variância aproximada $d_x/E_x^2$ e erro padrão $\sqrt{d_x}/E_x$. Esse erro padrão orienta cálculos de credibilidade e de flutuação limitada: dobrar a exposição mantendo a taxa verdadeira fixa multiplica o erro padrão por $1/\sqrt{2}$. Quando $d_x=120$ e $E_x=10{,}000$, a estimativa é $m_x=120/10000=0.012$ e o erro padrão aproximado é $\sqrt{120}/10000=10.95445/10000=0.001095$.

## Definição e notação

Para um intervalo de idade com $d_x$ óbitos e exposição central $E_x>0$ anos-pessoa, a taxa central de mortalidade é $m_x=d_x/E_x$. Em uma tábua de mortalidade com raiz $l_x$ e óbitos $d_x$ sob distribuição uniforme de óbitos, $E_x=l_x-d_x/2$ e $m_x=d_x/(l_x-d_x/2)=q_x/(1-q_x/2)$. A probabilidade de morte correspondente é $q_x=2m_x/(2+m_x)=m_x/(1+m_x/2)$. O estimador exige $E_x>0$ e uma contagem de óbitos não negativa.

## Hipóteses e escopo

- A exposição $E_x$ conta anos-pessoa em risco durante o intervalo de idade e é estritamente positiva.
- A relação $q_x=2m_x/(2+m_x)$ supõe distribuição uniforme de óbitos dentro do intervalo, ou equivalentemente exposição média $l_x-d_x/2$.
- Para o erro padrão de Poisson, as contagens de óbitos são modeladas como Poisson com média proporcional à exposição, dando variância aproximadamente igual à contagem observada.
- As taxas de mortalidade são definidas para um único intervalo de idade; comparar taxas entre intervalos exige atenção à largura do intervalo.

## Dedução

Por definição $m_x=d_x/E_x$. Sob óbitos uniformes ao longo do intervalo unitário, o número de vivos cai linearmente de $l_x$ até $l_x-d_x$, de modo que a integral dos vivos ao longo do ano é $\int_0^1(l_x-s d_x)\,ds=l_x-d_x/2$. Portanto $m_x=d_x/(l_x-d_x/2)$. Escrevendo $d_x=l_xq_x$ cancela-se $l_x$ e obtém-se $m_x=q_x/(1-q_x/2)$. Multiplicando ambos os lados por $(1-q_x/2)$ obtém-se $m_x-m_xq_x/2=q_x$, logo $m_x=q_x(1+m_x/2)$ e $q_x=m_x/(1+m_x/2)=2m_x/(2+m_x)$. Para a variância, $\operatorname{Var}(\hat m_x)=\operatorname{Var}(d_x)/E_x^2\approx d_x/E_x^2$, de modo que o erro padrão é $\sqrt{d_x}/E_x$.

## Exemplo resolvido

Um estudo de mortalidade observa $d=120$ óbitos sobre exposição central $E=10{,}000$ anos-pessoa na idade $x=65$. A taxa central de mortalidade é $m_{65}=120/10000=0.012$. Sob distribuição uniforme de óbitos, a probabilidade de morte em um ano correspondente é $q_{65}=2(0.012)/(2+0.012)=0.024/2.012=0.011928$. A probabilidade anual de sobrevivência implícita é $p_{65}=0.988072$. Tratando a contagem de óbitos como Poisson, o erro padrão da estimativa da taxa é $\sqrt{120}/10000=10.95445/10000=0.0010954$, de modo que um intervalo de confiança aproximado de 95 por cento é $0.012\pm1.96(0.001095)\approx(0.00985,0.01415)$.

## Contraexemplo

A fórmula de variância de Poisson é inadequada quando a contagem de óbitos não é gerada por eventos de Poisson independentes, por exemplo em uma pequena coorte fechada com óbitos fixos ou na presença de forte agrupamento. Se uma única catástrofe causa muitos dos 120 óbitos, a variância de $d$ excede sua média e $\sqrt{d}/E$ subestima a incerteza. Outra falha é usar $d/E_x$ como se fosse uma probabilidade: com mortalidade elevada $m_x$ pode exceder um mesmo que $q_x<1$. Por exemplo, se $l_x=1000$ e todos os 1000 morrem com distribuição uniforme no tempo, $m_x=1000/500=2.0$, que é claramente uma taxa por ano-pessoa e não uma probabilidade; o $q_x$ correspondente é $q_x=2(2)/(2+2)=1$.

## Erro comum

Um erro comum é dividir os óbitos pela contagem inicial $l_x$ e chamar o resultado de $m_x$; isso calcula $q_x$, não a taxa central. Inversamente, tratar $m_x$ de uma tabela de exposição como se fosse $q_x$ superestima a mortalidade sempre que a mortalidade é não desprezível, porque $q_x=m_x/(1+m_x/2)<m_x$. Outro erro é esquecer de multiplicar o erro padrão pelo fator de exposição correto, usando $\sqrt{d/E}$ em vez de $\sqrt{d}/E$; a variância de uma taxa escala como $1/E^2$ quando a contagem é fixa e como $1/E$ quando a taxa verdadeira é fixa e a contagem esperada cresce com $E$.

## Conceitos relacionados

Esta lição se apoia em Tábuas de mortalidade e contagens de sobrevivência pela raiz e em Calcular a média. Ela sustenta aplicações posteriores de agregação de risco e capital no domínio.
