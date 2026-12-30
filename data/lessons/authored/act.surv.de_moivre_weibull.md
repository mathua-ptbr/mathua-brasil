# Modelos de sobrevivência de De Moivre e Weibull

Os modelos de sobrevivência de De Moivre e Weibull são leis paramétricas clássicas que ilustram o contraste entre tempos de vida limitados e ilimitados. De Moivre supõe que as mortes estão uniformemente distribuídas entre o nascimento e uma idade limite fixa, tornando a sobrevivência linear na idade. Os modelos de Weibull especificam uma força de mortalidade em forma de potência, produzindo mortalidade flexível crescente, decrescente ou constante e um suporte de tempo de vida ilimitado.

## Sobrevivência de De Moivre até a idade x mais t

Sob a lei de De Moivre com idade limite $\omega$, a função de sobrevivência é $S(y)=1-y/\omega$ para $0\le y<\omega$ e zero para $y\ge\omega$. A densidade é $f(y)=1/\omega$ em $[0,\omega)$, de modo que toda idade ao nascer tem probabilidade igual, e a força de mortalidade é $\mu(y)=1/(\omega-y)$. A sobrevivência condicional da idade $x$ até $x+t$ é ${}_t p_x=(\omega-x-t)/(\omega-x)$. Com $\omega=110$, $x=30$ e $t=20$, ${}_{20}p_{30}=S(50)/S(30)=(60/110)/(80/110)=0,75$. O suporte limitado garante que a sobrevivência chega a zero na idade $\omega$.

## Força e tempo de vida esperado de De Moivre

A força de De Moivre é $\mu(y)=1/(\omega-y)$, que aumenta com a idade e tende ao infinito quando $y\to\omega$. Na idade $x+s$ com $0\le s<\omega-x$, $\mu(x+s)=1/(\omega-x-s)$. Com $\omega=110$, $x=30$ e $s=0$, $\mu(30)=1/80=0,0125$; com $s=20$, $\mu(50)=1/60=0,016667$. A esperança completa de tempo de vida futuro é $e_x=\int_0^{\omega-x}(\omega-x-t)/(\omega-x)\,dt=(\omega-x)/2$, de modo que na idade 30 com $\omega=110$, $e_{30}=40$ anos, e a variância do tempo de vida restante é $(\omega-x)^2/12=80^2/12=533,333$.

## Modelo de sobrevivência de Weibull

A função de sobrevivência de Weibull com escala $\lambda>0$ e forma $k>0$ é $S(t)=\exp(-(t/\lambda)^k)$ para $t\ge0$. Sua força de mortalidade é $\mu(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}$. Quando $k<1$ a força de mortalidade decresce a partir do infinito em $t=0$, quando $k=1$ o modelo se reduz à sobrevivência exponencial com força de mortalidade constante $1/\lambda$, e quando $k>1$ a força de mortalidade aumenta com a idade. Por exemplo, com $\lambda=50$ e $k=2$, $S(30)=\exp(-(30/50)^2)=\exp(-0,36)=0,697676$ e a força de mortalidade em $t=30$ é $(2/50)(30/50)=0,024$ por ano; a probabilidade de sobreviver de 30 a 40 é $S(40)/S(30)=\exp(-0,64+0,36)=\exp(-0,28)=0,755784$.

## Definição e notação

A lei de De Moivre com parâmetro $\omega>0$ tem função de sobrevivência $S(y)=1-y/\omega$ para $0\le y<\omega$ e $S(y)=0$ para $y\ge\omega$, densidade $1/\omega$ em $[0,\omega)$ e força $\mu(y)=1/(\omega-y)$. A função de sobrevivência de Weibull com escala $\lambda>0$ e forma $k>0$ é $S(t)=\exp(-(t/\lambda)^k)$ para $t\ge0$, com força de mortalidade $\mu(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}$ e densidade $f(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}\exp(-(t/\lambda)^k)$. Ambas exigem parâmetros positivos; Weibull permite qualquer $k>0$, enquanto De Moivre exige $0\le x<\omega$ para as fórmulas baseadas na idade.

## Hipóteses e escopo

- De Moivre supõe uma única distribuição uniforme das idades de morte até a idade limite fixa $\omega$ e nenhuma morte fora desse suporte.
- Weibull supõe vidas independentes com uma força de mortalidade em forma de potência determinada inteiramente pelos dois parâmetros $\lambda$ e $k$.
- As fórmulas de sobrevivência condicional exigem que a idade ou o tempo inicial esteja dentro do suporte onde a sobrevivência é positiva.
- O caso de forma $k=1$ de Weibull é exponencial e tem força constante, enquanto $k\ne1$ produz força variável no tempo.

## Dedução

Para De Moivre, parta da densidade constante $f(y)=1/\omega$ em $[0,\omega)$. Então $S(y)=\int_y^\omega f(u)\,du=(\omega-y)/\omega=1-y/\omega$, e $\mu(y)=f(y)/S(y)=(1/\omega)/(1-y/\omega)=1/(\omega-y)$. A sobrevivência condicional é $S(x+t)/S(x)=(\omega-x-t)/(\omega-x)$, e a integral $\int_0^{\omega-x}(\omega-x-t)/(\omega-x)\,dt=(\omega-x)/2$. Para Weibull, defina $S(t)=\exp(-(t/\lambda)^k)$ e derive: $S'(t)=-\frac{k}{\lambda}(t/\lambda)^{k-1}\exp(-(t/\lambda)^k)$, de modo que $f(t)=-S'(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}S(t)$ e $\mu(t)=f(t)/S(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}$.

## Exemplo resolvido

Sob De Moivre com $\omega=110$, uma vida com idade 30 tem sobrevivência condicional até a idade 50 igual a ${}_{20}p_{30}=S(50)/S(30)=(60/110)/(80/110)=0,75$. A força na idade 30 é $\mu(30)=1/(110-30)=0,0125$ por ano, e a esperança completa de vida é $e_{30}=(110-30)/2=40$ anos. Sob uma lei de Weibull com $\lambda=50$ e $k=2$, a sobrevivência até $t=30$ é $S(30)=\exp(-(30/50)^2)=\exp(-0,36)=0,697676$. A força de mortalidade em $t=30$ é $\mu(30)=(2/50)(30/50)^{1}=0,024$ por ano, e a probabilidade de sobreviver de 30 a 40 é $S(40)/S(30)=\exp(-(0,8)^2+(0,6)^2)=\exp(-0,64+0,36)=\exp(-0,28)=0,755784$.

## Contraexemplo

De Moivre dá sobrevivência zero além de $\omega$, de modo que prever sobrevivência até a idade $\omega+1$ não é apenas pequena, é impossível sob o modelo; aplicar a fórmula $(\omega-x-t)/(\omega-x)$ para $t>\omega-x$ produz uma probabilidade negativa, o que é inválido. Weibull evita essa fronteira, mas pode ser mal utilizado se $k<1$ em idades avançadas, porque a força de mortalidade decresce sem limite quando $t\to0$ e continua decrescendo, contradizendo a mortalidade observada em idades avançadas. Por exemplo, com $k=0,5$ e $\lambda=50$, a força de mortalidade na idade 1 é $(0,5/50)(1/50)^{-0,5}=0,01(7,071)=0,0707$, enquanto na idade 80 é $0,01(80/50)^{-0,5}=0,01(0,7906)=0,00791$, uma força de mortalidade decrescente que reduz o risco de morte com a idade.

## Erro comum

Um erro comum é tratar a escala $\lambda$ de Weibull como o tempo de vida médio. A média é $\lambda\Gamma(1+1/k)$, que é igual a $\lambda$ apenas quando $k=1$; para $k=2$ a média é $\lambda\Gamma(3/2)=\lambda\sqrt{\pi}/2\approx0,886\lambda$. Outro erro é usar a sobrevivência condicional de De Moivre sem verificar $t<\omega-x$, o que pode retornar silenciosamente uma probabilidade negativa; a fórmula tem uma fronteira de domínio em $x+t=\omega$.

## Conceitos relacionados

Esta aula se baseia nas leis de mortalidade de Gompertz e Makeham e na distribuição de Weibull. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
