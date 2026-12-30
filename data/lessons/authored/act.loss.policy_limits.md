# Limites de apólice, cosseguro e valor esperado limitado

Os limites de apólice limitam o pagamento da seguradora sobre um sinistro, protegendo contra sinistros individuais severos, enquanto o cosseguro divide o sinistro entre seguradora e segurado. Combinar franquias, limites e cosseguro produz uma função de pagamento em camadas. O valor esperado limitado $E[X\wedge u]$ é o bloco de construção básico para precificar limites e para calcular prêmios de excesso de danos e camadas de resseguro.

## Valor esperado limitado para um limite de apólice

O valor esperado limitado de um sinistro bruto $X$ no limite $u$ é $\mathrm{E}[X\wedge u]=\mathrm{E}[\min(X,u)]$. Para severidade exponencial com média $\theta$, $\mathrm{E}[X\wedge u]=\int_0^u(1-e^{-x/\theta})\,dx=\theta(1-e^{-u/\theta})$, ou equivalentemente $\mathrm{E}[X]-\mathrm{E}[(X-u)_+]=\theta-\theta e^{-u/\theta}$. Com $\theta=1.000$ e $u=500$, $\mathrm{E}[X\wedge u]=1.000(1-e^{-0,5})=1.000(0,393469)=393,47$. Quando $u\to\infty$, o valor esperado limitado se aproxima da média $\theta$; em $u=0$ ele é igual a zero.

## Pagamento esperado com franquia e limite de apólice

Com uma franquia ordinária $d$ e um sinistro máximo coberto $u>d$, a seguradora paga $Y=\min((X-d)_+,u-d)$, que é a camada de franquia ordinária entre $d$ e $u$. Sua esperança é $\mathrm{E}[(X-d)_+]-\mathrm{E}[(X-u)_+]=\mathrm{E}[X\wedge u]-\mathrm{E}[X\wedge d]$; para severidade exponencial, isso é $\theta(e^{-d/\theta}-e^{-u/\theta})$. Com $\theta=1.000$, $d=200$ e $u=800$, isso é $1.000(e^{-0,2}-e^{-0,8})=1.000(0,818731-0,449329)=369,40$. O resultado é positivo, menor que o pagamento apenas com franquia $\theta e^{-200/1000}=818,73$, e se anula se $u=d$.

## Participação do cosseguro em um sinistro com franquia

O cosseguro com participação $c\in[0,1]$ faz a seguradora pagar a fração $c$ do sinistro remanescente após qualquer franquia. Com uma franquia ordinária $d$ e sem limite, o pagamento esperado da seguradora é $c\theta e^{-d/\theta}$ para severidade exponencial. Com cosseguro $c$ e um limite de apólice, multiplique a esperança da camada por $c$. Com $\theta=1.000$, $d=200$ e $c=0,80$, o pagamento esperado por sinistro é $0,80(1.000)e^{-0,2}=654,99$. O cosseguro escala tanto os benefícios quanto a variabilidade linearmente em $c$, enquanto uma franquia fixa afeta proporcionalmente mais os sinistros pequenos.

## Definição e notação

O valor esperado limitado de um sinistro não negativo $X$ no limite $u\ge0$ é $\mathrm{E}[X\wedge u]=\mathrm{E}[\min(X,u)]$. Para severidade exponencial com média $\theta>0$, $\mathrm{E}[X\wedge u]=\theta(1-e^{-u/\theta})$. Com franquia ordinária $d\ge0$, sinistro máximo coberto $u\ge d$ e participação do cosseguro $c\in[0,1]$, o pagamento da seguradora é $Y=c\min((X-d)_+,u-d)$. Sua esperança para severidade exponencial é $c\theta(e^{-d/\theta}-e^{-u/\theta})$. Quando $u=d$, a camada tem largura zero e o pagamento esperado é zero; quando $d=0$, a expressão se reduz ao cosseguro sobre um sinistro limitado.

## Hipóteses e escopo

- O sinistro $X$ é não negativo e o limite de apólice $u$, a franquia $d$ e a participação do cosseguro $c$ são parâmetros contratuais fixos com $0\le c\le1$ e $0\le d\le u$.
- A função de pagamento é aplicada sinistro a sinistro, a menos que um limite agregado seja especificado, e as esperanças assumem sinistros independentes com distribuição de severidade idêntica.
- A severidade exponencial tem média constante $\theta$ e cauda sem memória; outras distribuições de severidade exigem suas próprias fórmulas de valor esperado limitado.
- O cosseguro multiplica a participação da seguradora no sinistro coberto, enquanto o segurado retém a fração restante, incluindo valores abaixo da franquia.

## Dedução

A identidade do valor esperado limitado decorre da integração da função de sobrevivência: $\mathrm{E}[X\wedge u]=\int_0^u\Pr(X>t)\,dt$. Para sobrevivência exponencial $e^{-t/\theta}$, essa integral é $\theta(1-e^{-u/\theta})$. Alternativamente, $\mathrm{E}[X\wedge u]=\mathrm{E}[X]-\mathrm{E}[(X-u)_+]=\theta-\theta e^{-u/\theta}$ usando a identidade de excesso de danos. O pagamento com franquia e limite pode ser escrito $(X-d)_+-(X-u)_+$ para $X\ge d$, que é igual a $\min((X-d)_+,u-d)$; tomando as esperanças, obtém-se $\theta e^{-d/\theta}-\theta e^{-u/\theta}$. Multiplicar pela participação do cosseguro $c$ escala toda a esperança por $c$, completando a fórmula.

## Exemplo resolvido

Considere severidade exponencial com média $\theta=1.000$. No limite $u=500$, o valor esperado limitado é $1.000(1-e^{-0,5})=393,47$. Com franquia $d=200$ e sinistro máximo coberto $u=800$, o pagamento esperado da seguradora é $1.000(e^{-0,2}-e^{-0,8})=1.000(0,818731-0,449329)=369,40$. Adicionando cosseguro $c=0,80$ com $d=200$ e sem limite, obtém-se $0,80(1.000)e^{-0,2}=654,99$. Como verificação, o valor esperado limitado em $d=200$ é $1.000(1-e^{-0,2})=181,27$, em $u=800$ é $1.000(1-e^{-0,8})=550,67$, e sua diferença $550,67-181,27=369,40$ confere com a fórmula da camada.

## Contraexemplo

A fórmula $\mathrm{E}[X\wedge u]=\theta(1-e^{-u/\theta})$ é específica para severidade exponencial e falha para um sinistro de Pareto de cauda pesada. Para um Pareto com índice de cauda $\alpha>1$, $X\wedge u$ tem esperança que cresce até uma média finita quando $u\to\infty$ somente se $\alpha>1$, e a convergência é mais lenta que a exponencial; aplicar a fórmula exponencial subestimaria o valor esperado limitado em limites moderados. Outra falha é usar $u$ sem verificar $u\ge d$: se $u<d$, a expressão $\min((X-d)_+,u-d)$ se torna negativa, violando a responsabilidade limitada, de modo que o contrato deve especificar $u\ge d$ e a fórmula deve ser restrita de acordo.

## Erro comum

Um erro comum é escrever $\mathrm{E}[X\wedge u]=\theta(1-e^{-u/\theta})$, mas depois tratar o limite de apólice como se aplicasse após a franquia ao sinistro total; a esperança da camada é a diferença dos valores esperados limitados em $u$ e $d$, e não simplesmente o valor esperado limitado em $u-d$. Outro erro é multiplicar pelo cosseguro após tomar a diferença incorretamente ou esquecer que o cosseguro escala tanto o pagamento esperado quanto a variância por $c^2$ para a variância. Os estudantes também confundem o sinistro máximo coberto $u$ com o limite de pagamento $u-d$; o parâmetro contratual $u$ é o limiar do sinistro, enquanto o pagamento máximo da seguradora na camada é $u-d$ antes do cosseguro.

## Conceitos relacionados

Esta aula se baseia em Franquias ordinárias e franchise e eliminação de sinistros. Ela fornece a base para Resseguro de quota-parte e excesso de danos.
