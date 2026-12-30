# Medida de capital pelo quantil do Valor em Risco

O Valor em Risco é uma medida de capital baseada em quantil: é o limiar de perda que não será excedido com uma probabilidade de confiança especificada. Para distribuições de severidade conhecidas, pode ser calculado a partir da função quantil e, para perdas agregadas, é frequentemente aproximado por uma distribuição normal usando os dois primeiros momentos. O VaR é intuitivo e amplamente utilizado na regulação, mas não é subaditivo e ignora a severidade das perdas além do limiar.

## Valor em Risco sob uma distribuição normal de perdas

Para uma variável aleatória de perda $L$ e nível de confiança $\alpha\in(0,1)$, o Valor em Risco é a inversa generalizada $\operatorname{VaR}_\alpha(L)=\inf\{x:\Pr(L\le x)\ge\alpha\}$. Para uma perda normal com média $\mu$ e desvio padrão $\sigma$, $\operatorname{VaR}_\alpha=\mu+z_\alpha\sigma$, em que $z_\alpha$ é o quantil da normal padrão na probabilidade $\alpha$. Com $\mu=100.000$, $\sigma=20.000$ e $\alpha=0,95$ usando $z=1,645$, $\operatorname{VaR}_{0,95}=100.000+1,645(20.000)=132.900$. Para um nível de 99 por cento com $z=2,326$, o VaR é $100.000+46.520=146.520$.

## Valor em Risco para perdas exponenciais

Para uma perda exponencial com média $\theta$, a sobrevivência é $\Pr(L>x)=e^{-x/\theta}$, então igualando $e^{-x/\theta}=1-\alpha$ obtém-se $\operatorname{VaR}_\alpha=-\theta\ln(1-\alpha)$. Com $\theta=1.000$ e $\alpha=0,95$, $\operatorname{VaR}_{0,95}=-1.000\ln(0,05)=2.995,73$. Com 99 por cento de confiança, $\operatorname{VaR}_{0,99}=-1.000\ln(0,01)=4.605,17$, mostrando como o VaR aumenta com o nível de confiança, mas permanece um único ponto da distribuição de perdas, e não uma esperança sobre a cauda.

## Aproximação normal para o VaR de Poisson composta

Para a perda agregada $S$ em um modelo de Poisson composta com taxa $\lambda$ e média de severidade exponencial $\theta$, a média é $\lambda\theta$ e a variância é $2\lambda\theta^2$. Uma aproximação normal para a distribuição agregada fornece $\operatorname{VaR}_\alpha\approx\lambda\theta+z_\alpha\theta\sqrt{2\lambda}$. Com $\lambda=4$, $\theta=1.000$ e $\alpha=0,95$ usando $z=1,645$, a média é $4.000$, a variância é $2(4)(10^6)=8.000.000$, o desvio padrão é $\sqrt{8.000.000}=2.828,43$ e o VaR aproximado é $4.000+1,645(2.828,43)=8.652,76$. A aproximação normal pode ser ruim quando a distribuição de Poisson composta é assimétrica ou tem alta probabilidade de zero sinistros.

## Definição e notação

Para uma variável aleatória de perda $L$ e nível de confiança $\alpha\in(0,1)$, o Valor em Risco é $\operatorname{VaR}_\alpha(L)=\inf\{x\in\mathbb{R}:\Pr(L\le x)\ge\alpha\}$. Para uma distribuição normal com média $\mu$ e desvio padrão $\sigma>0$, $\operatorname{VaR}_\alpha=\mu+z_\alpha\sigma$ em que $\Phi(z_\alpha)=\alpha$. Para uma distribuição exponencial com média $\theta>0$, $\operatorname{VaR}_\alpha=-\theta\ln(1-\alpha)$. Para um agregado de Poisson composta com taxa $\lambda>0$ e média de severidade exponencial $\theta>0$, a aproximação normal é $\operatorname{VaR}_\alpha\approx\lambda\theta+z_\alpha\theta\sqrt{2\lambda}$. Todas as fórmulas exigem a lei de probabilidade indicada e um nível de confiança válido.

## Hipóteses e escopo

- A distribuição de perdas é conhecida e contínua no quantil relevante, ou utiliza-se uma definição de inversa generalizada; as formas normal, exponencial e de Poisson composta indicadas exigem essas leis específicas.
- O nível de confiança $\alpha$ está estritamente entre zero e um, e o quantil escolhido da normal padrão $z_\alpha$ corresponde a esse nível de confiança.
- A aproximação normal para o agregado de Poisson composta baseia-se no teorema central do limite e não é confiável para $\lambda$ pequeno ou quantis muito altos.
- O VaR é um quantil determinístico da distribuição de perdas e não incorpora o tamanho esperado das perdas além do VaR.

## Dedução

A definição de quantil exige o menor $x$ com probabilidade acumulada $\alpha$. Para $L$ normal, a padronização fornece $\Pr((L-\mu)/\sigma\le x)=\Phi(x)$, então $\Phi((x-\mu)/\sigma)=\alpha$ e $x=\mu+\sigma\Phi^{-1}(\alpha)=\mu+z_\alpha\sigma$. Para $L$ exponencial, $\Pr(L\le x)=1-e^{-x/\theta}$ e igualando isso a $\alpha$ obtém-se $e^{-x/\theta}=1-\alpha$, então $x/\theta=-\ln(1-\alpha)$ e $x=-\theta\ln(1-\alpha)$. Para Poisson composta, os momentos decorrem do condicionamento em $N$ de Poisson: $\mathrm{E}[S]=\lambda\theta$ e $\operatorname{Var}(S)=\lambda\mathrm{E}[X^2]=2\lambda\theta^2$. Aplicando a fórmula do quantil normal com média $\mu=\lambda\theta$ e $\sigma=\theta\sqrt{2\lambda}$ obtém-se a aproximação indicada.

## Exemplo resolvido

Exemplo normal: $\mu=100.000$, $\sigma=20.000$, $\alpha=0,95$ e $z=1,645$ fornecem $\operatorname{VaR}_{0,95}=100.000+1,645(20.000)=132.900$. Exemplo exponencial: $\theta=1.000$ e $\alpha=0,95$ fornecem $\operatorname{VaR}_{0,95}=-1.000\ln(0,05)=2.995,73$. Exemplo de Poisson composta: $\lambda=4$, média de severidade exponencial $\theta=1.000$ e $\alpha=0,95$ fornecem média agregada $4.000$ e desvio padrão $\theta\sqrt{2\lambda}=1.000\sqrt 8=2.828,43$, então o VaR pela aproximação normal é $4.000+1,645(2.828,43)=4.000+4.652,76=8.652,76$. Como verificação, em $\alpha=0,50$ o VaR normal reduz-se à média $4.000$ porque $z_{0,5}=0$.

## Contraexemplo

O Valor em Risco falha na subaditividade. Considere dois riscos de inadimplência independentes, cada um perdendo 100 com probabilidade 0,05 e zero caso contrário. Em $\alpha=0,95$, cada perda individual tem $\operatorname{VaR}_{0,95}=0$ porque $\Pr(L=0)=0,95\ge0,95$, mas a perda combinada é positiva sempre que qualquer um dos dois entra em inadimplência, com probabilidade $1-0,95^2=0,0975>0,05$, então $\operatorname{VaR}_{0,95}(L_1+L_2)=200$. Assim, $\operatorname{VaR}_{0,95}(L_1+L_2)=200>0+0=\operatorname{VaR}(L_1)+\operatorname{VaR}(L_2)$, violando a subaditividade. Outra limitação é a cegueira de cauda: o VaR a 95 por cento nada diz sobre a perda média condicional a exceder o 95º percentil, razão pela qual o TVaR é usado junto com o VaR ou em seu lugar.

## Erro comum

Um erro comum é usar $-\theta\ln(\alpha)$ em vez de $-\theta\ln(1-\alpha)$ para o VaR exponencial; em $\alpha=0,95$ a expressão errada fornece 51,29 em vez de $2.995,73$. Outro erro é substituir um quantil unilateral pelo VaR enquanto se usa uma afirmação de confiança bilateral, misturando $z=1,96$ com um VaR unilateral de 95 por cento que deveria usar $z=1,645$. Na aproximação normal para o agregado de Poisson composta, os estudantes também esquecem o fator 2 na variância $2\lambda\theta^2$, usando $\lambda\theta^2$ e subestimando o desvio padrão por $\sqrt2$.

## Conceitos relacionados

Esta aula baseia-se no modelo de risco coletivo e em distribuições compostas. Ela fornece a base para o Valor em Risco de Cauda e o déficit esperado.
