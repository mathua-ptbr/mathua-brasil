# Risco de estoque por agrupamento e consolidação pela raiz quadrada

Consolidar a demanda de vários locais independentes em um único estoque agrupado reduz o estoque de segurança total porque flutuações aleatórias independentes se cancelam parcialmente quando a demanda é agregada. O desvio padrão de uma soma de variáveis independentes cresce com a raiz quadrada do número de termos, enquanto a soma dos desvios padrão individuais cresce linearmente. A diferença é o benefício da consolidação pela raiz quadrada que torna o estoque centralizado atraente.

## Definição e notação

Suponha que existam $k$ locais independentes, cada um com média de demanda idêntica $\mu$ por período e desvio padrão $\sigma$ por período. Sob agrupamento, a demanda total tem média $k\mu$, variância $k\sigma^2$ e desvio padrão $\sqrt{k}\sigma$. Com fator de segurança $z$, o estoque de segurança separado em todos os locais é
$$SS_{\text{sep}} = k z \sigma,$$
enquanto o estoque de segurança agrupado é
$$SS_{\text{pool}} = z \sigma \sqrt{k}.$$
A economia de estoque de segurança é
$$\Delta SS = z\sigma(k - \sqrt{k}).$$
O coeficiente de variação da demanda agrupada é
$$CV_{\text{pool}} = \frac{\sigma\sqrt{k}}{k\mu} = \frac{\sigma}{\mu\sqrt{k}},$$
e em porcentagem é $100\sigma/(\mu\sqrt{k})$.

## Hipóteses e dedução

O agrupamento de risco pressupõe que as demandas nos locais são independentes, identicamente distribuídas com variância finita e atendidas no mesmo nível de serviço de ciclo. Pressupõe que o estoque agrupado pode ser realocado para qualquer local com penalidade de transporte ou prazo de entrega desprezível e que as distribuições de demanda são estacionárias. Se as demandas forem correlacionadas, os termos de covariância alteram a variância do total agrupado.

Para variáveis aleatórias independentes, as variâncias se somam:
$$\operatorname{Var}\left(\sum_{i=1}^k D_i\right) = \sum_{i=1}^k \operatorname{Var}(D_i) = k\sigma^2.$$
Extraindo a raiz quadrada, obtém-se o desvio padrão agrupado $\sigma\sqrt{k}$. O estoque de segurança em um nível de serviço comum é proporcional ao desvio padrão, resultando em $z\sigma\sqrt{k}$ para o sistema agrupado. Comparando com $k z\sigma$, prova-se que o agrupamento nunca aumenta o estoque de segurança quando $k \ge 1$ e a independência se verifica, e a economia cresce aproximadamente de forma linear em $k$ porque $k - \sqrt{k}$ cresce com $k$.

O coeficiente de variação agrupado decorre da divisão do desvio padrão agrupado pela média agrupada. À medida que $k$ aumenta, o coeficiente de variação diminui por um fator $1/\sqrt{k}$, quantificando como a agregação melhora a estabilidade da previsão e reduz a variabilidade relativa.

## Algoritmo e exemplo resolvido

Para avaliar o agrupamento, estime a média e o desvio padrão da demanda de cada local, verifique a independência ou estime as correlações cruzadas, calcule a variância agrupada, multiplique pela raiz quadrada para obter o desvio padrão agrupado e, em seguida, aplique o fator de segurança para obter o estoque de segurança agrupado. Compare o estoque de segurança agrupado com a soma dos estoques de segurança separados de cada local no mesmo nível de serviço e verifique os custos de transporte e prazo de entrega que o agrupamento pode acrescentar.

Exemplo resolvido. Uma empresa consolida $k = 9$ locais independentes idênticos, cada um com desvio padrão de demanda $\sigma = 20$ unidades e fator de segurança $z = 2$. O estoque de segurança separado seria
$$SS_{\text{sep}} = 9 \times 2 \times 20 = 360 \text{ unidades}.$$
O estoque de segurança agrupado é
$$SS_{\text{pool}} = 2 \times 20 \times \sqrt{9} = 40 \times 3 = 120 \text{ unidades}.$$
A economia do agrupamento é $360 - 120 = 240$ unidades, coincidindo com $z\sigma(k-\sqrt{k}) = 40(9-3) = 240$.

Para um exemplo de coeficiente de variação, suponha que $k = 4$ locais tenham cada um média $\mu = 100$ e desvio padrão $\sigma = 30$. A média agrupada é 400 e o desvio padrão agrupado é $30\sqrt{4} = 60$, então o coeficiente de variação agrupado é $60/400 = 0,15$ ou 15 por cento. A fórmula fornece $100 \times 30/(100\sqrt{4}) = 15$ por cento.

## Contraexemplo

Correlação positiva perfeita destrói os benefícios do agrupamento. Suponha que todos os $k$ locais sofram choques de demanda em conjunto, de modo que $\operatorname{Corr}(D_i,D_j) = 1$. Então a variância agrupada é $k^2\sigma^2$ e o desvio padrão agrupado é $k\sigma$, igual à soma dos desvios padrão separados. O estoque de segurança agrupado é $z k\sigma$, idêntico ao estoque de segurança separado, então a economia pela raiz quadrada desaparece.

Um segundo contraexemplo é agrupar o estoque de segurança sem levar em conta o aumento do prazo de entrega ou do custo de transporte de um armazém central para locais remotos. A centralização pode reduzir o estoque de segurança em 240 unidades, mas aumentar o custo de envio expedido ou estender o prazo de entrega efetivo, elevando o custo total. O agrupamento de risco reduz o risco de estoque, mas não minimiza automaticamente o custo.

## Erros comuns

Os estudantes frequentemente extraem a raiz quadrada da variância média de forma incorreta ou aplicam $\sqrt{k}$ à demanda média em vez de à variância total. A média agrupada é $k\mu$, não $\sqrt{k}\mu$. Outro erro comum é comparar o estoque de segurança agrupado com o estoque de segurança de um único local em vez da soma sobre todos os $k$ locais.

Um erro relacionado é supor que o agrupamento produz a mesma redução percentual em todo nível de serviço ou distribuição de demanda. O fator da raiz quadrada se aplica ao desvio padrão sob independência e distribuições idênticas; diferenças nas médias, variâncias ou níveis de serviço dos locais exigem ponderação e agregação de variâncias em vez de um fator simples.

## Conceitos relacionados

O agrupamento de risco baseia-se na variância de somas de variáveis aleatórias independentes e na fórmula do estoque de segurança para políticas $(Q,R)$. Conecta-se a cadeias de suprimentos multi-echelon, em que o agrupamento ocorre em echelons, e a decisões de centralização no estilo do problema do jornaleiro quando as distribuições de demanda diferem entre os locais.
