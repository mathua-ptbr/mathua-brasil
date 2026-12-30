# Hedge dinâmico de delta e delta-gama

O hedge dinâmico mantém uma carteira neutra a movimentos do ativo-objeto por meio de rebalanceamentos periódicos. Um hedge de delta elimina o risco de preço de primeira ordem, mas, como o delta varia com o preço da ação, um movimento grande deixa exposição ao gama. O hedge de delta-gama acrescenta uma segunda posição em opções para neutralizar localmente tanto a primeira quanto a segunda derivadas, deixando os riscos de ordem superior e de volatilidade para serem geridos separadamente.

## Hedge dinâmico de delta e delta-gama: definição e hipóteses

Considere uma carteira com valor $V$, delta $\Delta_p=\partial V/\partial S$ e gama $\Gamma_p=\partial^2 V/\partial S^2$. Para uma pequena variação do preço da ação $\Delta S$, a expansão de Taylor de segunda ordem da variação do valor da carteira é
$$\Delta V\approx \Delta_p\,\Delta S+\frac{1}{2}\Gamma_p(\Delta S)^2.$$
Um hedge de delta zera o delta líquido; após um hedge neutro em delta, o lucro ou prejuízo local residual de um movimento da ação é $\frac{1}{2}\Gamma_p(\Delta S)^2$, que é a exposição ao gama. Para neutralizar tanto o delta quanto o gama usando ações do ativo-objeto mais um contrato de opção de hedge com delta $\Delta_h$ e gama $\Gamma_h$, escolha $n$ contratos de opção e $y$ ações para resolver
$$\Gamma_p+n\Gamma_h=0,\qquad \Delta_p+n\Delta_h+y=0.$$
A solução é $n=-\Gamma_p/\Gamma_h$ e $y=-(\Delta_p+n\Delta_h)$. Se a opção de hedge for cotada por contrato cobrindo cem ações, seu delta e seu gama nessas equações já estão em unidades por contrato ou por ação de forma consistente; use um multiplicador de contrato se as gregas forem cotadas por ação. O hedge de delta-gama é local e pressupõe negociação contínua e sem atrito, volatilidade constante e ausência de saltos. Ele falha se $\Gamma_h=0$, pois a equação do gama não pode ser resolvida, ou se o segundo instrumento tiver gama insuficiente; as derivadas de ordem superior do gama, o vega, o theta e o rho permanecem expostos.

## Hedge dinâmico de delta e delta-gama: dedução e fórmulas centrais

Derive a condição de neutralidade em delta ao longo do tempo usando a fórmula de Itô para ver por que o risco de gama é inevitável apenas com o ativo-objeto. Uma carteira autofinanciada com hedge de delta e valor $\Pi$ tem variação
$$d\Pi=\left(V_t+\frac{1}{2}\sigma^2 S^2 V_{SS}\right)dt,$$
porque o termo do delta cancela o choque browniano. O termo restante é proporcional ao gama e ao theta, de modo que uma posição neutra em delta ainda tem exposição local a movimentos da ação ao quadrado e à passagem do tempo. Acrescentar uma segunda opção fornece um segundo instrumento cujo gama pode cancelar o gama da carteira. Resolver as duas equações lineares para $n$ e $y$ faz os coeficientes de $\Delta S$ e $(\Delta S)^2$ se anularem na expansão de Taylor, de modo que o termo principal não coberto é cúbico em $\Delta S$, o que é pequeno para movimentos pequenos, mas cresce rapidamente para movimentos grandes. Na EDP de Black-Scholes esse hedge é exato apenas em tempo contínuo, com rebalanceamento contínuo e negociação sem atrito; o rebalanceamento discreto deixa delta e gama residuais entre negociações, e os saltos produzem variações de preço não locais que nenhum hedge local de gregas elimina.

## Hedge dinâmico de delta e delta-gama: exemplo resolvido e casos-limite

Suponha que uma carteira tenha delta 100,00 ações e gama 400,00. Uma opção de hedge tem delta 30,00 ações por contrato e gama 50,00 por contrato. Para zerar o gama, escolha
$$n=-\frac{\Gamma_p}{\Gamma_h}=-\frac{400.00}{50.00}=-8.00\text{ contratos},$$
de modo que o investidor vende a descoberto 8 contratos de opção. A posição em opções contribui com $n\Delta_h=-8.00\times 30.00=-240.00$ ações para o delta, deixando um delta residual de
$$\Delta_p+n\Delta_h=100.00-240=-140.00\text{ ações}.$$
Para completar o hedge, o investidor compra $y=-(\Delta_p+n\Delta_h)=140.00$ ações do ativo-objeto. Se a opção de hedge tivesse $\Gamma_h=0$, a equação do gama $-400/0$ seria indefinida: um instrumento linear, como o ativo-objeto ou um contrato a termo, tem gama zero e não pode alterar o gama de uma carteira, de modo que é necessária uma segunda opção com gama não nulo. Uma vez resolvidas as duas equações, um pequeno movimento da ação altera o valor apenas em terceira ordem; um movimento grande ainda deixa risco de gama e de vega, porque as gregas do hedge mudam.

## Contraexemplo e armadilhas comuns

A afirmação de que uma carteira neutra em delta-gama é completamente livre de risco para todos os movimentos da ação e mudanças de volatilidade é falsa. Zerar os dois primeiros termos da expansão de Taylor elimina apenas os termos linear e quadrático localmente; a terceira derivada, a passagem do tempo e o vega permanecem. Suponha que a carteira e a opção de hedge tenham o mesmo delta e o mesmo gama, mas vencimentos diferentes, de modo que seus vegas difiram; uma alta de um ponto percentual na volatilidade implícita altera as duas pernas em valores monetários diferentes, ainda que delta e gama estejam casados, produzindo perda ou ganho apesar do hedge de delta-gama. O exemplo respeita a álgebra linear do hedge e isola o risco de volatilidade ignorado, e não um erro aritmético.

### Erro comum

Um erro comum é esquecer de recalcular o delta após acrescentar a opção de hedge de gama, ou tratar cotações de gregas de opções por ação como por contrato quando o contrato cobre cem ações. Outro erro é tentar fazer hedge de gama apenas com o ativo-objeto, que tem gama zero, ou supor que o rebalanceamento contínuo é gratuito; custos de transação e spreads entre compra e venda tornam o rebalanceamento frequente caro. Por fim, um hedge de delta-gama não neutraliza o vega nem o theta, de modo que um choque de volatilidade ainda pode causar grandes variações a mercado.

## Conceitos relacionados

Esta aula se baseia em delta e gama, nas demais gregas vega, theta e rho, e na EDP de Black-Scholes. Ela conduz à gestão de risco na formação de mercado de opções, ao gamma scalping, à replicação estática de carteiras de opções e às limitações práticas do hedge discreto sob custos de transação e saltos.
