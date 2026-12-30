# Calibração sem arbitragem e modelo de Hull-White

O modelo de Hull-White estende a taxa curta de Vasicek com reversão à média ao permitir que o parâmetro de deriva dependa do tempo, de modo que o modelo corresponda exatamente à curva de juros inicial observada. A calibração escolhe a deriva dependente do tempo a partir da curva a termo inicial, mantendo a reversão à média e a volatilidade constantes, produzindo uma rede ou árvore sem arbitragem para precificar derivativos de taxa de juros.

## Calibração sem arbitragem de Hull-White: definição e hipóteses

O modelo de taxa curta de Hull-White sob a medida neutra ao risco pode ser escrito como
$$dr_t=\left(\theta(t)-a r_t\right)dt+\sigma\,dW_t,$$
ou, equivalentemente, como $dr_t=a(b(t)-r_t)dt+\sigma dW_t$, em que $a>0$ é a velocidade constante de reversão à média, $\sigma>0$ é a volatilidade constante e $\theta(t)$ (ou $b(t)=\theta(t)/a$) é uma função determinística do tempo escolhida pela calibração. Com um alvo de longo prazo constante $b$, a taxa esperada é $E[r_t]=b+(r_0-b)e^{-at}$. Para a calibração sem arbitragem a uma curva a termo inicial $f(0,t)$, a deriva satisfaz
$$\theta(t)=\frac{\partial f(0,t)}{\partial t}+a f(0,t)+\frac{\sigma^2}{2a}\left(1-e^{-2at}\right),$$
de modo que no instante zero
$$\theta(0)=f_t(0,0)+a f(0,0).$$
O processo gaussiano permite taxas negativas, e os preços de títulos de cupom zero têm forma afim calibrada de modo que $P(0,T)=\exp(-\int_0^T f(0,s)ds)$ corresponda à curva de mercado por construção. O modelo pressupõe negociação contínua e sem atritos, risco browniano de fator único, $a$ e $\sigma$ constantes, curva inicial determinística e ausência de saltos. Fixar $\theta(t)$ constante reduz Hull-White ao modelo de Vasicek; fixar $\sigma=0$ produz uma trajetória determinística de taxas que ainda corresponde à curva inicial; quando a curva a termo inicial é plana em $f_0$, a deriva dependente do tempo se simplifica para $\theta(t)=a f_0+\frac{\sigma^2}{2a}(1-e^{-2at})$.

## Calibração sem arbitragem de Hull-White: dedução e fórmulas centrais

Resolva a EDO linear com deriva determinística $\theta(t)$ por um fator integrante:
$$r_t=r_0e^{-at}+\int_0^t e^{-a(t-s)}\theta(s)\,ds+\sigma\int_0^t e^{-a(t-s)}\,dW_s.$$
A integral estocástica é gaussiana com variância $\frac{\sigma^2}{2a}(1-e^{-2at})$, de modo que $r_t$ tem distribuição normal e os preços de títulos podem ser obtidos por um ansatz afim $P(t,T)=\exp(A(t,T)-B(t,T)r_t)$ com $B(\tau)=(1-e^{-a\tau})/a$. Igualar a EDP de precificação de Vasicek com $\theta(t)$ dependente do tempo fornece uma EDO de Riccati $A'(t)=a\theta(t)B(t)-\frac{1}{2}\sigma^2B(t)^2$ e $B'=1-aB$. Exigir que o preço do título do modelo em $t=0$ seja igual ao fator de desconto de mercado $e^{-\int_0^T f(0,s)ds}$ para todo $T$ determina $A(0,T)$ em termos da curva observada e impõe a condição de deriva
$$\theta(t)=f_t(0,t)+a f(0,t)+\frac{\sigma^2}{2a}(1-e^{-2at}).$$
Avaliar em $t=0$ faz o último termo se anular, pois $1-e^0=0$, resultando em $\theta(0)=f_t(0,0)+a f(0,0)$. A transição condicional gaussiana é normal com média $b+(r_0-b)e^{-at}$ quando $b$ é constante e variância $\frac{\sigma^2}{2a}(1-e^{-2at})$, o que é a base para a construção da árvore trinomial e para a simulação de Monte Carlo com transições exatas.

## Calibração sem arbitragem de Hull-White: exemplo resolvido e casos-limite

Suponha que a curva a termo inicial com capitalização instantânea tenha nível $f(0,0)=4$ por cento e inclinação $f_t(0,0)=1$ por cento ao ano, e que a reversão à média de Hull-White seja $a=0.5$ por ano. A deriva calibrada no instante zero é
$$\theta(0)=1+0.5\times 4=3.00\text{ por cento ao ano}.$$
Se a taxa curta atual é 4 por cento e o alvo constante de longo prazo é $b=5$ por cento, então após $t=2$ anos a taxa curta esperada é
$$E[r_2]=5+(4-5)e^{-0.5\times 2}=5-e^{-1}=4.63\text{ por cento}.$$
No caso-limite $a\to0$ o efeito de reversão à média desaparece e a taxa esperada cresce linearmente com a deriva; quando a inclinação a termo é zero, o theta calibrado no instante zero é igual a $a$ vezes a taxa a termo inicial. Quando $\sigma$ é pequeno, a parte determinística da deriva domina e o modelo acompanha de perto a curva a termo inicial, enquanto a correção de convexidade $\sigma^2/(2a)(1-e^{-2at})$ cresce com o vencimento e a volatilidade.

## Contraexemplo e armadilhas comuns

A afirmação de que um modelo de Vasicek com parâmetros constantes pode corresponder exatamente a uma curva de juros inicial observada arbitrária é falsa. No Vasicek com $\theta,b,r_0,a,\sigma$ constantes, toda a trajetória futura das taxas esperadas fica fixada por quatro parâmetros, de modo que a curva a termo inicial $f(0,t)$ fica restrita a uma única forma funcional gerada por esses parâmetros; uma curva plana e uma curva fortemente corcunda ou acentuadamente invertida geralmente não podem ser ambas correspondidas pelo mesmo conjunto de parâmetros constantes. Hull-White corrige isso tornando $\theta(t)$ dependente do tempo, acrescentando exatamente graus de liberdade suficientes para corresponder a $f(0,t)$ ponto a ponto por meio de $\theta(t)=f_t(0,t)+a f(0,t)+\cdots$. O modelo de parâmetros constantes satisfaz sua própria EDE, de modo que a falha não é um defeito do cálculo estocástico, mas da flexibilidade insuficiente para ajustar a curva de mercado.

### Erro comum

Um erro comum é calibrar Hull-White fixando um $\theta$ constante e depois reescalando a curva de juros, o que perde a correspondência exata com a curva zero inicial. Outro erro é esquecer o termo de convexidade $\frac{\sigma^2}{2a}(1-e^{-2at})$ ao calibrar $\theta(t)$ a uma curva a termo, ou confundir o alvo de reversão à média $b(t)=\theta(t)/a$ com a taxa a termo instantânea $f(0,t)$; os dois diferem pelos termos de inclinação e convexidade. Na implementação, o passo de tempo e a grade da árvore devem preservar a condição de deriva sem arbitragem, e taxas negativas continuam possíveis sob o modelo gaussiano, a menos que se escolha uma especificação diferente de taxa curta.

## Conceitos relacionados

Esta aula se baseia no modelo de taxa curta de Vasicek, em taxas a termo e na calibração sem arbitragem da estrutura a termo. Ela conduz ao arcabouço de Heath-Jarrow-Morton, a árvores trinomiais de taxa de juros, à precificação de swaptions e caplets e aos modelos de fator de desconto estocástico usados na gestão de risco de renda fixa.
