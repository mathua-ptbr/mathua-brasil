# Desigualdade de Lundberg e ruína exponencial exata

A teoria da ruína quantifica a probabilidade de que o excedente de uma seguradora caia abaixo de zero em algum momento. A desigualdade de Lundberg fornece um limite superior exponencial universal em termos do coeficiente de ajustamento e, para sinistros exponenciais, a probabilidade exata de ruína tem forma exponencial correspondente com um prefator simples. Invertendo a probabilidade exata de ruína, determina-se o capital inicial necessário para manter o risco de ruína abaixo de uma meta.

## Limite superior da desigualdade de Lundberg

A desigualdade de Lundberg afirma que a probabilidade de ruína última satisfaz $\psi(u)\le e^{-Ru}$ para capital inicial $u\ge0$, onde $R$ é o coeficiente de ajustamento da equação de Lundberg. O limite é válido sob as hipóteses de Cramér-Lundberg e a condição de lucro líquido positivo. Para sinistros exponenciais com média $\mu$ e carregamento de segurança $\theta$, $R=\theta/((1+\theta)\mu)$. Com $\mu=1.000$, $\theta=0,20$ e $u=10.000$, $R=1/6.000$ e o limite é $e^{-10000/6000}=e^{-1,666667}=0,188876$.

## Probabilidade exata de ruína para sinistros exponenciais

Para sinistros exponenciais, a probabilidade exata de ruína última é $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$ com $R=\theta/((1+\theta)\mu)$. Esta satisfaz o limite superior de Lundberg porque $1/(1+\theta)<1$ e compartilha a mesma taxa de decaimento exponencial. Com $\mu=1.000$, $\theta=0,20$ e $u=10.000$, $R=1/6.000$, $e^{-Ru}=0,188876$ e $\psi(u)=0,188876/1,20=0,157396$. Em $u=0$, a fórmula dá $\psi(0)=1/(1+\theta)$, que é menor que um quando $\theta>0$ porque a deriva positiva do prêmio pode elevar o excedente acima de zero antes do primeiro sinistro de grande porte.

## Capital inicial para uma probabilidade de ruína alvo

A mesma fórmula exata pode ser resolvida para o capital inicial necessário para tornar $\psi(u)$ não maior que uma probabilidade alvo $\eta$. Impondo $\frac{1}{1+\theta}e^{-Ru}\le\eta$, obtém-se $e^{-Ru}\le(1+\theta)\eta$ e, portanto, $u\ge\frac{1}{R}\ln\frac{1}{(1+\theta)\eta}=\frac{(1+\theta)\mu}{\theta}\ln\frac{1}{(1+\theta)\eta}$. Com $\mu=1.000$, $\theta=0,20$ e ruína alvo $\eta=0,05$, o capital inicial necessário é $(1,20\cdot1.000/0,20)\ln(1/(1,20\cdot0,05))=6.000\ln(1/0,06)=6.000(2,813411)=16.880,46$. Esta fórmula fornece o capital considerando o prefator $1/(1+\theta)$, não apenas o limite de Lundberg.

## Definição e notação

No modelo de Cramér-Lundberg com coeficiente de ajustamento $R>0$, a desigualdade de Lundberg afirma $\psi(u)\le e^{-Ru}$ para todo $u\ge0$, onde $\psi(u)=\Pr(\inf_{t\ge0}U(t)<0\mid U(0)=u)$ é a probabilidade de ruína última. Para severidade de sinistros exponencial com média $\mu>0$ e carregamento de segurança $\theta>0$, $R=\theta/((1+\theta)\mu)$ e a probabilidade exata de ruína é $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$. O capital que garante $\psi(u)\le\eta$ para $0<\eta<1/(1+\theta)$ é $u=\frac{(1+\theta)\mu}{\theta}\ln\frac{1}{(1+\theta)\eta}$. As fórmulas exigem $\theta>0$, $\mu>0$ e um coeficiente de ajustamento válido.

## Hipóteses e escopo

- O excedente da seguradora segue o processo de Cramér-Lundberg com chegadas de sinistros de Poisson, severidades i.i.d. e condição de lucro líquido positivo $c>\lambda\mu$.
- Os sinistros são pagos imediatamente e os prêmios são coletados continuamente, sem despesas ou receita de investimento, de modo que o excedente é a reserva de risco clássica.
- Para a fórmula exponencial exata, a severidade dos sinistros é exponencial com média $\mu$ e aplica-se o coeficiente de ajustamento $R=\theta/((1+\theta)\mu)$.
- A probabilidade alvo $\eta$ deve satisfazer $0<\eta<1/(1+\theta)$ para que a fórmula do capital produza um capital inicial finito e positivo; caso contrário, apenas o prefator já excede $\eta$.

## Dedução

A desigualdade de Lundberg segue da aplicação do martingal $e^{-R U(t)}$: como $R$ resolve a equação de Lundberg, $\mathrm{E}[e^{-R(U(t)-u)}]=1$ sob a condição de lucro líquido positivo, e parando no instante de ruína, juntamente com o teorema da parada opcional, obtém-se $1\ge e^{-Ru}\mathrm{E}[e^{-R U(\tau)}\mid\tau<\infty]\psi(u)\ge e^{-Ru}\psi(u)$, pois $U(\tau)\le0$ implica $e^{-R U(\tau)}\ge1$. Para sinistros exponenciais, resolvendo a equação de renovação ou usando a propriedade sem memória, obtém-se $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$; derivando ou substituindo, verifica-se que satisfaz a equação integro-diferencial de ruína. Invertendo $\frac{1}{1+\theta}e^{-Ru}\le\eta$, obtém-se $-Ru\le\ln((1+\theta)\eta)$, logo $u\ge-\frac{1}{R}\ln((1+\theta)\eta)=\frac{1}{R}\ln\frac{1}{(1+\theta)\eta}$, e substituindo $1/R=(1+\theta)\mu/\theta$ obtém-se a fórmula do capital.

## Exemplo resolvido

Considere sinistros exponenciais com média $\mu=1.000$, carregamento de segurança $\theta=0,20$ e capital inicial $u=10.000$. O coeficiente de ajustamento é $R=0,20/(1,20\cdot1.000)=1/6.000=0,000166667$. O limite de Lundberg é $e^{-Ru}=e^{-10000/6000}=e^{-1,666667}=0,188876$. A probabilidade exata de ruína é $\psi(u)=\frac{1}{1,20}(0,188876)=0,157396$. Para uma probabilidade de ruína alvo $\eta=0,05$ com os mesmos $\mu$ e $\theta$, o capital necessário é $u=(1,20\cdot1.000/0,20)\ln(1/(1,20\cdot0,05))=6.000\ln(1/0,06)=6.000(2,813411)=16.880,46$. Substituindo este $u$ de volta em $\psi$, obtém-se $e^{-16880,46/6000}=e^{-2,813411}=0,060000$ e $\psi(u)=\frac{1}{1,20}(0,060000)=0,050000=\eta$.

## Contraexemplo

A fórmula exata $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$ é específica para tamanhos de sinistros exponenciais. Para uma distribuição de severidade de Pareto, a probabilidade de ruína decai como lei de potência em vez de exponencialmente, de modo que usar a fórmula exponencial com a mesma média e carregamento subestima o risco de ruína para capital elevado. Outra falha é usar a desigualdade de Lundberg como se fosse uma igualdade: em $u=\ln 2/R$, o limite é igual a 0,5, enquanto para sinistros exponenciais a probabilidade exata é $0,5/(1+\theta)<0,5$; reportar o limite como a probabilidade de ruína a superestima. Por fim, se $\theta\le0$, a condição de lucro líquido positivo falha e a ruína ocorre quase certamente a partir de qualquer capital finito, de modo que nem a desigualdade nem a fórmula exata se aplicam.

## Erro comum

Um erro comum é omitir o prefator $1/(1+\theta)$ na probabilidade exata de ruína exponencial e citar o limite de Lundberg $e^{-Ru}$ como o valor exato. Outro erro é colocar o prefator no expoente ou multiplicar o expoente por $(1+\theta)$; o prefator é uma constante multiplicativa independente de $u$. Na fórmula do capital, os estudantes frequentemente omitem o fator $(1+\theta)$ dentro do logaritmo, resolvendo $e^{-Ru}\le\eta$ em vez de $\frac{1}{1+\theta}e^{-Ru}\le\eta$, o que produz um capital inicial pequeno demais para atingir a meta.

## Conceitos relacionados

Esta aula baseia-se em Condição de lucro líquido positivo e Coeficiente de ajustamento de Lundberg. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
