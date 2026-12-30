# Credibilidade de Buhlmann pela estatística bayesiana empírica linear

A credibilidade de Buhlmann é o método bayesiano empírico linear para estimar a média de um risco quando o parâmetro de risco é aleatório em um coletivo. Ela escolhe o peso de credibilidade que minimiza o erro quadrático esperado entre as combinações lineares da média do coletivo e a média amostral do risco. O peso depende apenas do número de observações e do parâmetro estrutural $k$, a razão entre a variância de processo esperada e a variância das médias hipotéticas.

## Fator de credibilidade de Buhlmann

Seja $\Theta$ indexando os riscos de um coletivo, com média do risco $\mu(\Theta)=\mathrm{E}[X\mid\Theta]$ e variância de processo $v(\Theta)=\operatorname{Var}(X\mid\Theta)$. Defina a variância de processo esperada $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ e a variância das médias hipotéticas $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$. O parâmetro estrutural de Buhlmann é $k=\mathrm{EPV}/\mathrm{VHM}$. Dadas $n$ observações independentes de um risco com média amostral $\bar X$, o fator de credibilidade é $Z=n/(n+k)$ e o prêmio de credibilidade é $Z\bar X+(1-Z)\mu$, em que $\mu=\mathrm{E}[\mu(\Theta)]$ é a média do coletivo. Com $n=5$ e $k=10$, $Z=5/15=0,333333$.

## Prêmio de credibilidade de Buhlmann

Para $n=10$, $k=5$, média observada $\bar X=1.200$ e média do coletivo $\mu=1.000$, o fator de credibilidade é $Z=10/15=0,666667$. O prêmio de credibilidade é $0,666667(1.200)+0,333333(1.000)=800+333,33=1.133,33$. A estimativa fica entre a média do coletivo e a média observada porque $0<Z<1$; um $n$ maior ou um $k$ menor empurra $Z$ em direção a um e dá mais peso à experiência do próprio risco.

## Parâmetros estruturais EPV e VHM

Os parâmetros estruturais podem ser estimados a partir dos dados, mas uma vez dados $\mathrm{EPV}$ e $\mathrm{VHM}$ a fórmula é direta. Com $\mathrm{EPV}=500$ e $\mathrm{VHM}=250$, $k=500/250=2$. Um $k$ pequeno em relação a $n$ significa que os riscos diferem substancialmente em suas médias subjacentes em relação ao ruído dentro do risco, de modo que a experiência ganha credibilidade rapidamente. Por outro lado, um $\mathrm{EPV}$ grande ou um $\mathrm{VHM}$ pequeno produz um $k$ grande, exigindo muitas observações antes que a média amostral do risco domine a média do coletivo.

## Definição e notação

No modelo de credibilidade de Buhlmann, as observações de um risco são independentes e identicamente distribuídas condicionalmente a um parâmetro de risco $\Theta$. Sejam $\mu(\Theta)=\mathrm{E}[X\mid\Theta]$, $v(\Theta)=\operatorname{Var}(X\mid\Theta)$, $\mu=\mathrm{E}[\mu(\Theta)]$, $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ e $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$. O parâmetro estrutural é $k=\mathrm{EPV}/\mathrm{VHM}$ quando $\mathrm{VHM}>0$, e o fator de credibilidade para $n$ observações é $Z=n/(n+k)$. A estimativa de credibilidade de Buhlmann é $Z\bar X+(1-Z)\mu$. O modelo exige segundos momentos finitos e $\mathrm{VHM}$ positivo para que $k$ seja finito.

## Hipóteses e escopo

- Condicionalmente ao parâmetro de risco $\Theta$, as observações $X_1,\dots,X_n$ são independentes e identicamente distribuídas com média e variância condicionais finitas.
- Os parâmetros de risco variam entre o coletivo com variância finita $\mathrm{VHM}>0$, e uma média do coletivo $\mu$ está disponível para empréstimo.
- O estimador é restrito a combinações lineares da média do coletivo e da média amostral; a credibilidade de Buhlmann não é a média a posteriori bayesiana exata, a menos que a média a posteriori seja linear por acaso.
- As observações têm pesos iguais e a mesma exposição, de modo que a média amostral é o resumo natural; a ponderação por exposição é a extensão de Buhlmann-Straub.

## Dedução

Considere um estimador da forma $Z\bar X+(1-Z)\mu$ e minimize seu erro quadrático esperado em relação a $Z$. Condicionalmente a $\Theta$, $\bar X$ tem média $\mu(\Theta)$ e variância $v(\Theta)/n$. O erro quadrático médio é $\mathrm{E}[(Z(\bar X-\mu(\Theta))+(Z-1)(\mu(\Theta)-\mu))^2]$. Os termos cruzados se anulam em esperança porque $\mathrm{E}[\bar X-\mu(\Theta)\mid\Theta]=0$ e $\mathrm{E}[\mu(\Theta)-\mu]=0$. Logo, o objetivo é $Z^2\mathrm{EPV}/n+(1-Z)^2\mathrm{VHM}$. Derivando em relação a $Z$ e igualando a derivada a zero, obtém-se $2Z\mathrm{EPV}/n-2(1-Z)\mathrm{VHM}=0$, de modo que $Z(\mathrm{EPV}/n+\mathrm{VHM})=\mathrm{VHM}$ e $Z=\mathrm{VHM}/(\mathrm{VHM}+\mathrm{EPV}/n)=n/(n+\mathrm{EPV}/\mathrm{VHM})=n/(n+k)$.

## Exemplo resolvido

Tome $n=10$, $k=5$, média observada $\bar X=1.200$ e média do coletivo $\mu=1.000$. O fator de credibilidade é $Z=10/(10+5)=10/15=0,666667$. O prêmio de credibilidade é $Z\bar X+(1-Z)\mu=0,666667(1.200)+0,333333(1.000)=800+333,33=1.133,33$. Para $n=5$ e $k=10$, $Z=5/15=0,333333$. Se $\mathrm{EPV}=500$ e $\mathrm{VHM}=250$, então $k=500/250=2$, de modo que com $n=10$ o fator de credibilidade sobe para $Z=10/12=0,833333$. Dobrar a exposição dobra o numerador de $Z$ enquanto $k$ permanece fixo, aumentando a credibilidade sem limite em direção a um.

## Contraexemplo

Se $\mathrm{VHM}=0$, todos os riscos têm a mesma média verdadeira e $k$ é infinito; então $Z=n/(n+k)=0$ para todo $n$ finito, de modo que a experiência do próprio risco não recebe credibilidade alguma e a média do coletivo é ótima. Isso não é uma falha da fórmula, mas um caso-limite que mostra que heterogeneidade nula elimina o valor dos dados individuais. Outra falha é usar a credibilidade de Buhlmann quando as observações dentro de um risco são correlacionadas: a dedução pressupõe independência condicional, de modo que correlação serial positiva torna o tamanho efetivo da amostra menor que $n$ e $Z=n/(n+k)$ superestima a credibilidade. Por fim, se a média do coletivo é mal estimada ou os riscos não são permutáveis, a contração em direção a essa média enviesa as estimativas.

## Erro comum

Um erro comum é colocar $k$ no numerador, escrevendo $Z=k/(n+k)$ ou $Z=n/(n+k)$ com $k$ invertido. Se $\mathrm{EPV}$ é grande em relação a $\mathrm{VHM}$, a credibilidade deve ser baixa, de modo que $k=\mathrm{EPV}/\mathrm{VHM}$ pertence ao denominador com $n$ no numerador. Outro erro é usar $k=\mathrm{VHM}/\mathrm{EPV}$; para $\mathrm{EPV}=500$ e $\mathrm{VHM}=250$ o $k$ correto é 2, não 0,5. Os estudantes também confundem a estimativa de credibilidade com a variância ou o desvio padrão a posteriori; $Z$ é um peso sobre a média, não uma porcentagem de redução de variância.

## Conceitos relacionados

Esta aula se baseia em Credibilidade bayesiana exata e prioris conjugadas e em Variância. Ela fornece a base para a credibilidade ponderada por exposição de Buhlmann-Straub.
