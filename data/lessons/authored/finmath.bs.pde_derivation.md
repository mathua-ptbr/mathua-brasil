# EDP de Black-Scholes-Merton via hedge delta

A equação diferencial parcial de Black-Scholes-Merton precifica derivativos europeus sobre uma ação que segue um movimento browniano geométrico, combinando a fórmula de Itô com um hedge delta. Ao escolher a posição na ação de modo a eliminar o termo browniano aleatório, o portfólio com hedge torna-se localmente livre de risco, de modo que a ausência de arbitragem força seu retorno a ser igual à taxa livre de risco. A EDP resultante contém a volatilidade e a taxa de juros, mas não o retorno esperado da ação.

## Dedução da EDP de Black-Scholes-Merton: definição e hipóteses

Seja $V(S,t)$ o preço de um derivativo europeu sobre uma ação $S$ que segue $dS=\mu S\,dt+\sigma S\,dW$ com $\sigma>0$ constante e taxa livre de risco $r$ constante, e suponha que a ação não paga dividendos. A EDP de Black-Scholes-Merton é
$$\frac{\partial V}{\partial t}+\frac{1}{2}\sigma^2 S^2\frac{\partial^2 V}{\partial S^2}+rS\frac{\partial V}{\partial S}-rV=0.$$
Um hedge delta mantém uma opção e fica vendido em $\Delta=\partial V/\partial S$ ações, de modo que o valor do portfólio é $\Pi=V-\Delta S$ e sua variação instantânea é
$$d\Pi=\left(\frac{\partial V}{\partial t}+\frac{1}{2}\sigma^2 S^2\frac{\partial^2 V}{\partial S^2}\right)dt$$
quando $\Delta=V_S$. O portfólio é localmente livre de risco, então a ausência de arbitragem exige $d\Pi=r\Pi\,dt=r(V-SV_S)\,dt$, o que, após rearranjo, fornece a EDP. A condição terminal é $V(S,T)=g(S)$ para um payoff europeu $g$, com comportamento de fronteira adequado ao payoff quando $S\to 0$ e $S\to\infty$. A dedução pressupõe negociação contínua sem atritos, venda a descoberto, divisibilidade perfeita, ausência de custos de transação, volatilidade e taxa constantes, e MBG sem saltos. O retorno esperado da ação $\mu$ cancela-se no hedge e, portanto, não aparece na EDP de precificação.

## Dedução da EDP de Black-Scholes-Merton: dedução e fórmulas centrais

A fórmula de Itô aplicada a $V(S,t)$ fornece
$$dV=\left(V_t+\mu S V_S+\frac{1}{2}\sigma^2 S^2 V_{SS}\right)dt+\sigma S V_S\,dW.$$
A própria ação satisfaz $dS=\mu S\,dt+\sigma S\,dW$. Forme o portfólio autofinanciado com hedge delta $\Pi=V-\Delta S$ com $\Delta$ mantido constante ao longo do intervalo instantâneo. Então
$$d\Pi=dV-\Delta dS=\left(V_t+\mu S V_S+\frac{1}{2}\sigma^2 S^2 V_{SS}-\Delta\mu S\right)dt+\left(\sigma S V_S-\Delta\sigma S\right)dW.$$
Escolher $\Delta=V_S$ elimina o coeficiente de $dW$, deixando uma variação determinística igual a $(V_t+\frac{1}{2}\sigma^2 S^2 V_{SS})dt$. Como o portfólio é livre de risco no instante, seu retorno deve ser igual à taxa livre de risco: $d\Pi=r\Pi\,dt=r(V-V_S S)\,dt$. Igualando o coeficiente determinístico e rearranjando, obtém-se $V_t+\frac{1}{2}\sigma^2 S^2 V_{SS}+rSV_S-rV=0$. Qualquer outra escolha de $\Delta$ deixa risco browniano que não pode ser precificado apenas pela taxa livre de risco, e é por isso que o hedge delta é o passo fundamental.

## Dedução da EDP de Black-Scholes-Merton: exemplo resolvido e casos de fronteira

Suponha que uma opção tenha valor $V=10$ dólares, delta $\Delta=0,6$, a ação seja negociada a $S=100$ dólares e a taxa livre de risco seja de 5 por cento. O termo de custo de financiamento na EDP é
$$r(V-\Delta S)=0,05(10-0,6\times 100)=-2,50\text{ dólares por ano}.$$
Para uma ação a 100 dólares com volatilidade de 20 por cento e gama da opção $\Gamma=0,02$, o termo de convexidade é
$$\frac{1}{2}\sigma^2 S^2\Gamma=0,5(0,20)^2(100)^2(0,02)=4,00\text{ dólares por ano}.$$
Se um operador está vendido em 10 contratos de opção de compra que controlam 1000 ações e o delta da opção é 0,6 por ação, o hedge delta exige a compra de
$$10\times 100\times 0,6=600,00\text{ ações}.$$
No limite de volatilidade nula, o termo de convexidade se anula e a EDP se reduz a uma relação de desconto determinística; com gama nula, o hedge local perde sua sensibilidade de segunda ordem.

## Contraexemplo e armadilhas comuns

A afirmação de que o retorno esperado da ação $\mu$ precisa ser estimado para precificar uma opção europeia sob Black-Scholes é falsa. A dedução cancela $\mu$ quando $\Delta=V_S$ remove o coeficiente browniano, e a EDP contém apenas $\sigma$, $r$ e o payoff. Por exemplo, duas ações com o mesmo $S=100$, $\sigma=20$ por cento e $r=5$ por cento, mas retornos esperados de 5 por cento e 15 por cento, têm os mesmos preços de compra e de venda em Black-Scholes, porque o portfólio com hedge delta rende apenas a taxa livre de risco em ambos os casos. Ambas as ações satisfazem as hipóteses do MBG e diferem apenas no retorno físico, de modo que o exemplo isola a irrelevância de $\mu$.

### Erro comum

Um erro comum é construir um hedge com um número fixo de ações e esquecer de rebalancear conforme o delta muda, o que reintroduz o risco de gama de segunda ordem; a dedução da EDP é instantânea e contínua. Outro erro é omitir o termo de financiamento $r(V-\Delta S)$ ao igualar o retorno do portfólio com hedge à taxa livre de risco, ou usar um retorno esperado físico em vez da taxa livre de risco. Por fim, a EDP pressupõe negociação contínua e ausência de saltos; o hedge discreto e o risco de salto invalidam a replicação exata.

## Conceitos relacionados

Esta aula baseia-se no movimento browniano geométrico, na fórmula de Itô e na replicação por ausência de arbitragem. Ela conduz à fórmula fechada de Black-Scholes por meio de uma mudança de variáveis para a equação do calor, às gregas da opção como derivadas da solução e à representação de Feynman-Kac dos preços de derivativos.
