# Franquias ordinárias e de franquia e razão de eliminação de perdas

As franquias exigem que o segurado arque com a primeira parcela de cada perda, reduzindo tanto o número quanto o tamanho dos sinistros pequenos. Uma franquia ordinária subtrai um valor fixo de cada perda acima do ponto de retenção, enquanto uma franquia de franquia paga a perda integral assim que ela ultrapassa o limite. Os pagamentos esperados da seguradora e a razão de eliminação de perdas quantificam o efeito do desenho da franquia sobre os custos do seguro.

## Pagamento esperado com uma franquia ordinária

Com uma franquia ordinária $d$, a seguradora paga $Y=(X-d)_+=\max(X-d,0)$ para uma severidade bruta por perda $X$. Para severidade exponencial com média $\theta$, a propriedade sem memória fornece $\mathrm{E}[Y]=\mathrm{E}[(X-d)_+]=\int_d^\infty(x-d)\theta^{-1}e^{-x/\theta}\,dx=\theta e^{-d/\theta}$. Se o número esperado de sinistros anuais é $n$, o pagamento agregado esperado da seguradora é $n\theta e^{-d/\theta}$. Com $n=50$, $\theta=1{,}000$ e $d=200$, o pagamento esperado por sinistro é $1{,}000e^{-0.2}=818.73$ e o pagamento anual esperado é $50(818.73)=40{,}936.53$.

## Pagamento esperado com uma franquia de franquia

Sob uma franquia de franquia, a seguradora paga a perda integral $X$ se $X>d$ e paga zero se $X\le d$. Assim, o pagamento é $X\mathbf{1}_{X>d}$ e sua esperança para severidade exponencial é $\int_d^\infty x\theta^{-1}e^{-x/\theta}\,dx=(d+\theta)e^{-d/\theta}$. Multiplicando pelo número esperado de sinistros $n$, obtém-se o pagamento anual esperado $n(d+\theta)e^{-d/\theta}$. Com $n=50$, $\theta=1{,}000$ e $d=200$, isso é $50(1{,}200)e^{-0.2}=60{,}000(0.818731)=49{,}123.88$, que é maior do que o pagamento com franquia ordinária porque a perda segurada acima do limite recebe o valor integral em vez de apenas o excedente.

## Razão de eliminação de perdas sob severidade exponencial

A razão de eliminação de perdas mede a fração da perda esperada bruta removida por uma franquia: $\mathrm{LER}=\mathrm{E}[X]-\mathrm{E}[(X-d)_+]/\mathrm{E}[X]$ para uma perda ou a redução análoga para perdas limitadas. Para severidade exponencial, $\mathrm{LER}=1-e^{-d/\theta}$. Com $\theta=1{,}000$ e $d=200$, $\mathrm{LER}=1-e^{-0.2}=1-0.818731=0.181269$, de modo que a franquia elimina cerca de 18,13 por cento da perda esperada. A LER aumenta com $d/\theta$ e tende a um à medida que a franquia cresce em relação à perda média, mas o faz a uma taxa decrescente.

## Definição e notação

Para uma perda bruta não negativa $X$, uma franquia ordinária $d\ge0$ faz com que o pagamento da seguradora seja $Y_{\text{ord}}=(X-d)_+=\max(X-d,0)$. Uma franquia de franquia paga $Y_{\text{fran}}=X\mathbf{1}_{X>d}$. A razão de eliminação de perdas para uma franquia é $\mathrm{LER}=(\mathrm{E}[X]-\mathrm{E}[Y])/\mathrm{E}[X]$ quando $\mathrm{E}[X]>0$ e $Y$ é o pagamento segurado retido. Para severidade exponencial com média $\theta>0$, $\mathrm{E}[(X-d)_+]=\theta e^{-d/\theta}$, $\mathrm{E}[X\mathbf{1}_{X>d}]=(d+\theta)e^{-d/\theta}$ e $\mathrm{LER}=1-e^{-d/\theta}$. As franquias exigem $d\ge0$ e médias finitas.

## Hipóteses e escopo

- As franquias aplicam-se separadamente a cada perda ou sinistro, a menos que uma franquia agregada diferente seja especificada.
- A severidade tem uma distribuição bruta conhecida, exponencial com média $\theta$ nos exemplos de forma fechada, e o número de sinistros é independente da severidade.
- O pagamento com franquia ordinária é limitado apenas pelo valor da perda acima de $d$; os limites de apólice são considerados separadamente, a menos que sejam adicionados ao contrato.
- A razão de eliminação de perdas usa a perda esperada bruta no denominador e exige severidade esperada positiva.

## Dedução

Para qualquer $X$ não negativa, $\mathrm{E}[(X-d)_+]=\int_d^\infty\Pr(X>t)\,dt=\int_d^\infty(x-d)f_X(x)\,dx$. Para a sobrevivência exponencial $\Pr(X>t)=e^{-t/\theta}$, a integral de sobrevivência fornece $\int_d^\infty e^{-t/\theta}\,dt=\theta e^{-d/\theta}$. Para o pagamento de franquia, $\mathrm{E}[X\mathbf{1}_{X>d}]=\int_d^\infty x\theta^{-1}e^{-x/\theta}\,dx$; integrando por partes ou escrevendo $x=(x-d)+d$, obtém-se $\theta e^{-d/\theta}+d e^{-d/\theta}=(d+\theta)e^{-d/\theta}$. A LER é $(\theta-\theta e^{-d/\theta})/\theta=1-e^{-d/\theta}$ para a esperança de perda decomponível; multiplicar o número esperado de sinistros pela esperança por sinistro fornece os pagamentos agregados anuais esperados.

## Exemplo resolvido

Seja o número esperado de sinistros $n=50$, a média de severidade exponencial $\theta=1{,}000$ e a franquia $d=200$. Para uma franquia ordinária, o pagamento esperado da seguradora por perda é $\theta e^{-d/\theta}=1{,}000e^{-0.2}=818.73$, e o pagamento agregado anual esperado é $50(818.73)=40{,}936.53$. Para uma franquia de franquia, o pagamento esperado por perda é $(d+\theta)e^{-d/\theta}=1{,}200(0.818731)=982.48$, resultando em pagamento anual esperado de $49{,}123.88$. A perda anual bruta esperada é $50(1{,}000)=50{,}000$, então a LER da franquia ordinária é $1-e^{-0.2}=0.181269$, e a perda eliminada é $50{,}000-40{,}936.53=9{,}063.47$.

## Contraexemplo

As fórmulas abreviadas em $d$ e $\theta$ exigem a severidade exponencial sem memória. Para uma severidade uniforme em $[0,M]$, uma franquia ordinária $d<M$ tem pagamento esperado $\int_d^M(x-d)/(M)\,dx=(M-d)^2/(2M)$, não $\theta e^{-d/\theta}$. Usar a fórmula exponencial com $\theta=M/2$ e $d=M/4$ pode dar uma resposta muito diferente porque a severidade exponencial tem suporte à direita infinito, enquanto a severidade uniforme é limitada. Outra falha é aplicar uma franquia por sinistro a perdas anuais agregadas; se uma apólice tem três sinistros pequenos abaixo de $d$, uma franquia agregada pode pagar sobre a soma mesmo que nenhum sinistro individual ultrapasse o limite por sinistro. Por fim, se $d$ excede a perda máxima possível, o pagamento ordinário é zero, enquanto a fórmula exponencial permanece positiva para todo $d$ finito.

## Erro comum

Um erro comum é supor que o pagamento com franquia de franquia é igual ao pagamento ordinário mais $d$; ele é $X$ em $X>d$, o que equivale ao pagamento ordinário $X-d$ mais $d$, de modo que, condicionado a ultrapassar $d$, é maior em $d$, mas a esperança incondicional difere em $d e^{-d/\theta}$ porque a probabilidade de ultrapassar $d$ é $e^{-d/\theta}$. Outro erro é escrever a LER como $d/\theta$ ou como $d/\mathrm{E}[X]$; a LER exponencial é $1-e^{-d/\theta}$, que é não linear e menor que $d/\theta$ para $d/\theta$ positivo. Por fim, esquecer de multiplicar uma esperança por sinistro pelo número esperado de sinistros fornece um número por sinistro quando a questão pede um valor agregado anual.

## Conceitos relacionados

Esta lição baseia-se em Distribuições de frequência e severidade de sinistros. Ela fornece a base para Limites de apólice, cosseguro e valor esperado limitado.
