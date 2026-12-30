# Parada ótima e o problema da secretária

Problemas de parada ótima decidem quando interromper um processo estocástico e coletar uma recompensa, equilibrando o valor de parar agora contra o valor esperado de continuar. O princípio da programação dinâmica compara o pagamento imediato de parada com o valor de continuação. O problema da secretária é o clássico problema de parada sem informação, em que candidatos chegam em ordem aleatória, a decisão de aceitar é irrevogável e o objetivo é selecionar o melhor candidato.

## Definição e notação

Seja $(X_t)_{t \ge 0}$ um processo de Markov observado sequencialmente, $g(x)$ a recompensa por parar no estado $x$ e $\mathcal{F}_t$ o histórico até o tempo $t$. Um tempo de parada $\tau$ é um tempo aleatório cujo evento $\{\tau \le t\}$ depende apenas da informação disponível até $t$. O valor de parada ótima em um horizonte finito $T$ satisfaz a recursão de programação dinâmica
$$V_T(x) = g(x) \quad \text{na decisão final}, \qquad V_t(x) = \max\left\{ g(x),\; \mathbb{E}\left[V_{t+1}(X_{t+1}) \mid X_t = x\right] \right\}.$$
Para um horizonte infinito com fator de desconto $\beta < 1$, a recursão é $V(x) = \max\{g(x), \beta \mathbb{E}[V(X_1) \mid X_0 = x]\}$. Para indução retroativa em dois estágios, se continuar produz valores igualmente prováveis $a,b,c$, o valor de continuação é $(a+b+c)/3$ e o valor ótimo é $\max\{v, (a+b+c)/3\}$.

No problema da secretária com $n$ candidatos em ordem uniformemente aleatória, uma política de limiar rejeita os primeiros $r$ candidatos e então aceita o próximo candidato que seja o melhor visto até o momento. A probabilidade de selecionar o melhor global é
$$P_n(r) = \frac{r}{n} \sum_{j=r}^{n-1} \frac{1}{j}.$$
O corte ótimo $r^*$ maximiza essa probabilidade para $1 \le r \le n-1$ e, para $n$ grande, é aproximadamente $n/e$.

## Hipóteses e dedução

As hipóteses de parada ótima incluem: um processo estocástico ou distribuição conhecida, estado observado, capacidade de parar apenas em épocas de decisão, recompensa $g$ realizada ao parar, ausência de recordação de oportunidades rejeitadas e otimização da recompensa esperada. O problema da secretária acrescenta uma ordem de chegada uniformemente aleatória de $n$ candidatos, apenas informação de ordem relativa (sem pontuações cardinais), decisões irrevogáveis e o objetivo de escolher o único melhor candidato. Ele supõe que o tomador de decisão descobre se cada candidato é o melhor até o momento, mas não se é o melhor global.

A recursão de Bellman decorre do princípio de otimalidade no primeiro instante de decisão. No estado $x$, ou se para e recebe $g(x)$, ou se continua; após continuar, a natureza transita para um próximo estado e o tomador de decisão age otimamente a partir daí, produzindo a esperança condicional de $V_{t+1}$. Tomar o maior dos dois valores fornece o valor. A existência de tempos de parada ótimos sob condições de integrabilidade decorre da teoria de martingais e da indução retroativa em horizonte finito.

Para o problema da secretária, condicione ao melhor candidato global estar na posição $j$. Sob a política de limiar, se $j \le r$, o melhor foi rejeitado e a probabilidade de sucesso é zero. Se $j > r$, a política seleciona o candidato na posição $j$ exatamente quando o melhor entre as posições $1,\dots,j-1$ ocorre dentro das primeiras $r$ posições rejeitadas. Entre as primeiras $j-1$ posições, o melhor tem igual probabilidade de ocupar qualquer uma delas, de modo que a probabilidade de estar nas primeiras $r$ é $r/(j-1)$. Somando sobre $j = r+1,\dots,n$ com probabilidade $1/n$ de o melhor estar na posição $j$, obtém-se
$$P_n(r) = \sum_{j=r+1}^{n} \frac{1}{n}\frac{r}{j-1} = \frac{r}{n}\sum_{k=r}^{n-1}\frac{1}{k}.$$
Maximizar em relação a $r$ fornece o corte ótimo discreto; a aproximação contínua que substitui a soma por uma integral dá $r/n \approx 1/e$.

## Algoritmo e exemplo resolvido

Para um problema de parada em horizonte finito, comece na última época de decisão com valor igual ao pagamento de parada, depois trabalhe de trás para frente calculando a esperança de continuação e tomando o máximo. Registre a região de parada onde o pagamento de parada é pelo menos o valor de continuação. Para o problema da secretária, avalie $P_n(r)$ para todo inteiro $r = 1,\dots,n-1$ e escolha o $r$ maximizador, mantendo o primeiro em caso de empate. Para problemas de dois estágios, calcule a média dos possíveis resultados de continuação e compare com a oferta atual.

Exemplo resolvido. Em um problema da secretária com $n = 5$ candidatos, suponha que a política rejeite os primeiros $r = 2$ candidatos e então aceite o primeiro recorde subsequente. A probabilidade de sucesso é
$$P_5(2) = \frac{2}{5}\left(\frac{1}{2} + \frac{1}{3} + \frac{1}{4}\right) = \frac{2}{5} \times \frac{13}{12} = \frac{26}{60} \approx 0{,}4333.$$
Verificando outros cortes: $r=1$ dá $(1/5)(1+1/2+1/3+1/4) \approx 0{,}4167$, $r=3$ dá $(3/5)(1/3+1/4)=0{,}3500$ e $r=4$ dá $(4/5)(1/4)=0{,}2000$. Assim, $r^* = 2$ é ótimo para $n = 5$.

Para um problema de parada ótima em dois estágios, suponha que a oferta atual seja $v = 40$. Se o planejador continuar, a oferta final é igualmente provável de ser 20, 50 ou 80. O valor de continuação é
$$\frac{20 + 50 + 80}{3} = 50{,}00,$$
de modo que o pagamento esperado ótimo é $\max(40, 50) = 50{,}00$ e o planejador deve continuar.

## Contraexemplo

Uma regra de parada que ignora o tempo restante ou a informação futura pode ser subótima. No exemplo de dois estágios, aceitar a oferta atual 63 apenas porque ela excede a média de todas as ofertas possíveis pode ser pior do que continuar se a verdadeira distribuição de continuação for favorável; inversamente, continuar sempre no último estágio abre mão de recompensas positivas garantidas. O programa dinâmico deve comparar os valores de parar e continuar no conjunto de informação real.

Outro contraexemplo é aplicar o corte do problema da secretária a problemas em que valores cardinais são observados e a recordação é permitida. Com valores cardinais completos e recordação, pode-se esperar e escolher o máximo entre todos os valores observados, alcançando uma probabilidade de sucesso diferente e geralmente maior. As hipóteses de ausência de informação e de recordação são essenciais para a fórmula da secretária. De modo semelhante, uma ordem de chegada adversarial em vez de uniformemente aleatória pode fazer a estratégia de limiar falhar gravemente.

## Erros comuns

Os estudantes frequentemente interpretam $r$ na fórmula da secretária como o número de aceitações ou confundem $r$ com o limiar de probabilidade. Aqui $r$ é o número de candidatos iniciais rejeitados antes que qualquer um possa ser aceito. Outro erro omite o primeiro período rejeitado da soma, usando $j=r+1$ no denominador em vez de $k = j-1$ começando em $r$.

Nas recursões de parada dinâmica, um erro comum usa o máximo esperado das ofertas futuras como se a previsão estivesse disponível. A parada ótima compara o valor de parar com o valor esperado de continuação sob decisões futuras ótimas, não o valor esperado de um máximo clarividente. Por fim, os estudantes esquecem de descontar o valor de continuação quando a formulação de horizonte infinito usa $\beta < 1$.

## Conceitos relacionados

A parada ótima baseia-se em programação dinâmica e na teoria de martingais de tempos de parada. O problema da secretária conecta-se à estatística de recordes e ao corte assintótico $1/e$, enquanto a recursão de parada em horizonte finito fundamenta a precificação de opções americanas, a teoria da busca e os problemas de decisão sequencial.
