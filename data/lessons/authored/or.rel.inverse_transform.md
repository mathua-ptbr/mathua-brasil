# Amostragem por transformação inversa e por aceitação-rejeição

A simulação estocástica gera variáveis aleatórias de distribuições especificadas usando números pseudorrandômicos uniformes. O método da transformação inversa mapeia uma variável uniforme através da função de distribuição acumulada inversa e é exato para distribuições contínuas. A amostragem por aceitação-rejeição, em vez disso, propõe valores a partir de uma distribuição envoltória fácil e aceita as propostas com probabilidade proporcional à razão entre o alvo e a envoltória, produzindo amostras exatas quando uma envoltória domina o alvo.

## Definição e notação

Seja $U \sim \mathrm{Uniform}(0,1)$ uma variável aleatória uniforme contínua e seja $F$ uma função de distribuição acumulada. Para uma distribuição contínua com $F$ estritamente crescente, a variável por transformação inversa é
$$X = F^{-1}(U),$$
que satisfaz $\Pr(X \le x) = \Pr(F^{-1}(U) \le x) = \Pr(U \le F(x)) = F(x)$. Para uma distribuição exponencial com taxa $\lambda > 0$, $F(x) = 1 - e^{-\lambda x}$ para $x \ge 0$ e resolver $U = 1 - e^{-\lambda X}$ fornece
$$X = -\frac{\ln(1-U)}{\lambda} = -\frac{\ln U}{\lambda}$$
porque $1-U$ tem a mesma distribuição uniforme que $U$.

Para uma distribuição uniforme discreta sobre os inteiros $\{1, \dots, n\}$, a função de distribuição acumulada inversa mapeia $U$ para
$$X = \left\lceil n U \right\rceil.$$
Para uma distribuição discreta geral com valores de FDA $F_1 < F_2 < \dots < F_n$, gere $U$ e escolha o menor $k$ com $U \le F_k$.

Na aceitação-rejeição, suponha que a densidade alvo seja $f(x)$ e que a densidade proposta $g(x)$ satisfaça $f(x) \le M g(x)$ para alguma constante $M \ge 1$ e todo $x$ no suporte. Sorteie a proposta $Y \sim g$, sorteie $U \sim \mathrm{Uniform}(0,1)$ de forma independente e aceite se $U \le f(Y)/(M g(Y))$. A probabilidade de aceitação é $1/M$. Se cada proposta tem sucesso com probabilidade $p$, o número esperado de propostas para obter $r$ aceitações é $r/p$.

## Hipóteses e dedução

A amostragem por transformação inversa pressupõe que a FDA é conhecida e invertível, seja analiticamente, seja por busca numérica de raízes, e que há um gerador uniforme confiável com valores uniformes independentes disponível. Para distribuições discretas, a FDA inversa é uma função escada com convenções explícitas de fronteira para evitar mapear $U = 0$ ao índice zero. A aceitação-rejeição pressupõe $f(x) \le M g(x)$ em todo o suporte, que as propostas podem ser sorteadas facilmente a partir de $g$ e que as decisões de aceitação usam uniformes independentes. Não é necessário conhecer a constante de normalização de $f$ se a razão for limitada.

A prova da transformação inversa é a transformação integral de probabilidade. Para $F$ contínua, $\Pr(X \le x) = \Pr(F^{-1}(U) \le x)$. Aplicando $F$ crescente a ambos os lados, obtém-se $\Pr(U \le F(x)) = F(x)$, pois $U$ é uniforme em $(0,1)$. Para uma FDA contínua crescente, isso prova a exatidão. Para a exponencial, $1-U$ e $U$ têm distribuição uniforme idêntica em $(0,1)$, então tanto $-\ln(1-U)/\lambda$ quanto $-\ln U/\lambda$ são válidos. Para a uniforme discreta, intervalos de comprimento $1/n$ mapeiam para os inteiros $1,\dots,n$: $\{U : (k-1)/n < U \le k/n\}$ corresponde a $X = k$, que é exatamente $\lceil nU \rceil$ para $U \in (0,1]$.

A correção da aceitação-rejeição segue do cálculo da distribuição condicional de $Y$ aceito. Para qualquer conjunto mensurável $A$, a probabilidade de que uma única proposta seja aceita com $Y \in A$ é
$$\int_A \int_0^{f(y)/(Mg(y))} du\, g(y)\,dy = \int_A \frac{f(y)}{M}\,dy.$$
Integrar sobre todos os $y$ fornece probabilidade de aceitação $1/M$ e dividir por $1/M$ produz a densidade aceita $f(y) = M \cdot f(y)/M$, provando que as amostras aceitas seguem o alvo $f$. A probabilidade de aceitação é $1/M$, independente da normalização de $f$ quando as constantes são absorvidas em $M$. Para probabilidade de aceitação de Bernoulli $p$, o número de tentativas até $r$ sucessos segue a distribuição binomial negativa com média $r/p$.

## Algoritmo e exemplo resolvido

Para a transformação inversa, sorteie $U$ do gerador uniforme, calcule $F^{-1}(U)$ analiticamente ou por busca binária sobre valores tabelados da FDA e retorne $X$. Para a aceitação-rejeição, sorteie $Y$ da proposta $g$, sorteie $U$ independente e aceite se $U \le f(Y)/(Mg(Y))$, caso contrário repita; acompanhe a taxa de aceitação para monitorar a eficiência. Para um número fixo desejado de aceitações, o número esperado de propostas pode ser planejado a partir da probabilidade de aceitação.

Exemplo resolvido. Para uma distribuição exponencial com taxa $\lambda = 2$ e sorteio uniforme $U = 0,25$, a variável por transformação inversa é
$$X = -\frac{\ln(0,25)}{2} = \frac{1,3863}{2} \approx 0,6931.$$

Para amostragem uniforme discreta sobre os inteiros de 1 a 20 com $U = 0,37$, o valor gerado é
$$X = \lceil 20 \times 0,37 \rceil = \lceil 7,40 \rceil = 8.$$

Para aceitação-rejeição com probabilidade de aceitação $p = 25$ por cento e uma exigência de $r = 5$ amostras aceitas, o número esperado de propostas é
$$\frac{r}{p} = \frac{5}{0,25} = 20,00.$$

## Contraexemplo

A aceitação-rejeição falha se a constante da envoltória for escolhida pequena demais, de modo que $M g(x) < f(x)$ em algum ponto. Suponha densidade alvo $f(x) = 2x$ em $[0,1]$ e proposta uniforme $g(x)=1$ com $M = 1,5$. Em $x = 0,9$, $f(0,9) = 1,8 > 1,5 \cdot 1 = 1,5$, então a razão excede um e o teste de aceitação pode aceitar com probabilidade acima de um ou falhar em normalizar corretamente. A envoltória correta precisa de $M \ge \max_x f(x)/g(x) = 2$. Um $M$ pequeno demais enviesa a distribuição aceita em direção a regiões onde a razão foi subcoberta.

Um segundo contraexemplo diz respeito às fronteiras da inversão discreta. Para uniforme em $\{1,\dots,5\}$ com $U = 0,2$, o ingênuo $1 + \lfloor nU \rfloor = 1 + \lfloor 1 \rfloor = 2$, enquanto $\lceil nU \rceil = \lceil 1 \rceil = 1$; na fronteira exata $U = k/n$, as convenções de piso e teto diferem e devem atribuir probabilidade $1/n$ a cada ponto sem sobreposição. Além disso, se um gerador pseudorrandômico pode retornar zero exato, $-\ln U$ é infinito; implementações robustas evitam o zero ou usam $1-U$.

## Erros comuns

Os estudantes frequentemente esquecem que a transformação inversa para distribuições discretas usa intervalos baseados em probabilidades acumuladas e deve escolher o menor $k$ com $F_k \ge U$; usar o piso sem cuidado aloca incorretamente os pontos de fronteira. Outro erro confunde a taxa $\lambda$ com a média $1/\lambda$ na fórmula exponencial, escrevendo $-\lambda \ln U$ em vez de $-\ln U/\lambda$.

Na aceitação-rejeição, um erro frequente é contar as propostas aceitas em vez do total de propostas ou esquecer que a eficiência escala como $1/M$, de modo que uma envoltória folgada é correta, mas lenta. Os estudantes também usam a mesma variável uniforme para a proposta e para a decisão de aceitação, o que as correlaciona e quebra a prova; as duas uniformes devem ser independentes. Por fim, não verificar os limites do suporte pode permitir propostas fora do suporte do alvo e distorcer as amostras aceitas.

## Conceitos relacionados

A amostragem por transformação inversa usa transformações integrais de probabilidade e números pseudorrandômicos uniformes. A amostragem por aceitação-rejeição oferece alternativas quando a inversão é difícil e se conecta à integração de Monte Carlo. Esses amostradores alimentam a geração de eventos em simulação de eventos discretos e métodos de redução de variância, como variáveis antitéticas e amostragem estratificada.
