# Índice de Gittins e algoritmos de limite superior de confiança

Duas grandes abordagens resolvem o dilema entre exploração e explotação em problemas de bandit. Os índices de Gittins fornecem uma política de índice exata para braços de Bernoulli ou markovianos gerais com horizonte infinito e desconto, em que cada braço recebe uma pontuação de prioridade calculada independentemente dos outros braços e o braço de maior índice é jogado. Os algoritmos de limite superior de confiança fornecem desempenho prático em tempo finito com bônus de confiança explícitos e garantias de arrependimento. Ambos reduzem uma decisão com múltiplos braços ao cálculo de um único número por braço.

## Definição e notação

Para um bandit com múltiplos braços e desconto com fator de desconto $\beta \in [0,1)$, um único braço é um processo de Markov com recompensas e transições de estado. O índice de Gittins de um braço no estado $x$ é
$$\nu(x) = \sup_{\tau \ge 1} \frac{\mathbb{E}\left[\sum_{t=0}^{\tau-1} \beta^t R_t \mid X_0 = x\right]}{\mathbb{E}\left[\sum_{t=0}^{\tau-1} \beta^t \mid X_0 = x\right]},$$
em que o supremo é tomado sobre tempos de parada $\tau$ em relação às observações do braço. É a melhor recompensa descontada possível por unidade de tempo descontada que se pode obter jogando esse braço até que uma regra de parada o aposente. A política de Gittins escolhe o braço com maior $\nu(x)$ em cada época de decisão.

Para um fluxo de recompensas determinístico de dois períodos, $r_0$ agora e $r_1$ no próximo período, o numerador para parar após dois períodos é $r_0 + \beta r_1$ e o denominador é $1 + \beta$, enquanto parar após um período dá a razão $r_0$. Assim, o índice de Gittins de dois períodos é
$$\max\left\{ r_0, \frac{r_0 + \beta r_1}{1+\beta} \right\}.$$
Para uma regra de limite superior de confiança, se o braço $k$ foi jogado $n_k$ vezes com $s_k$ sucessos e horizonte $T$, o índice UCB1 é
$$\hat\mu_k + \sqrt{\frac{2\ln T}{n_k}} = \frac{s_k}{n_k} + \sqrt{\frac{2\ln T}{n_k}}.$$
Para recompensas limitadas não negativas com média empírica $m_k$ e contagem de jogadas $n_k$, o mesmo bônus de exploração $\sqrt{2\ln T/n_k}$ é adicionado. A política UCB seleciona o braço de maior índice.

## Hipóteses e dedução

A otimalidade do índice de Gittins pressupõe braços independentes, horizonte infinito com desconto $\beta < 1$, transições de estado do braço independentes dos outros braços e a capacidade de observar o estado de cada braço. Sob essas hipóteses, o teorema do índice afirma que uma política ótima, em cada época, joga um braço com índice de Gittins máximo. O teorema não vale exatamente para horizonte finito sem desconto, em que a política ótima pode depender de quantas jogadas restam em todos os braços. Também exige braços independentes; braços correlacionados quebram a decomposição por índice.

Os algoritmos de limite superior de confiança pressupõem braços independentes com recompensas limitadas em um intervalo conhecido, por exemplo recompensas de Bernoulli em $[0,1]$, de modo que a desigualdade de Hoeffding fornece um limite superior de alta probabilidade para a média verdadeira. Para recompensas de Bernoulli, Hoeffding dá $\Pr(\hat\mu_k - \mu_k \le -\sqrt{2\ln T/n_k})$ pequeno. O bônus diminui com $n_k$ à medida que a informação se acumula e aumenta com $\ln T$ à medida que mais braços competem por confiança ao longo do horizonte $T$. A análise de arrependimento do UCB1 mostra que as contagens esperadas de jogadas de braços subótimos crescem no máximo logaritmicamente, resultando em arrependimento $O(\ln T)$.

A fórmula de dois períodos de Gittins vem diretamente da definição restrita a tempos de parada $\tau \in \{1,2\}$. Para $\tau = 1$, o numerador $r_0$ dividido pelo denominador 1 é igual a $r_0$. Para $\tau = 2$, a recompensa descontada esperada é $r_0 + \beta r_1$ e o tempo descontado esperado é $1+\beta$. O supremo sobre os dois tempos de parada é o máximo entre eles e, se $r_1 \le r_0$, então a média ponderada é no máximo $r_0$, de modo que o índice é igual a $r_0$; se $r_1 > r_0$, continuar eleva o índice acima de $r_0$.

## Algoritmo e exemplo resolvido

Para uma política de índice de Gittins, calcule ou aproxime o índice de cada braço a partir de sua posterior ou estado de Markov atual, jogue o braço de maior índice, observe sua recompensa e atualize sua posterior, depois recalcule seu índice. Para um braço de Bernoulli com prior beta, os índices exigem programação dinâmica ou tabelas de calibração; para fluxos de recompensas determinísticos, avalie o supremo da razão recompensa-tempo sobre as regras de parada. Para UCB, inicialize cada braço com uma jogada e, a cada passo, calcule a média empírica mais o bônus $\sqrt{2\ln t/n_k}$ e jogue o braço maximizador.

Exemplo resolvido. Um braço tem $s = 12$ sucessos em $n = 20$ jogadas com horizonte total $T = 500$. Seu índice UCB1 é
$$\frac{12}{20} + \sqrt{\frac{2\ln 500}{20}} = 0{,}6000 + \sqrt{\frac{2 \times 6{,}2146}{20}} = 0{,}6000 + \sqrt{0{,}6215} \approx 1{,}3883.$$
A média empírica é 0,6 e o bônus de exploração é cerca de 0,7883, de modo que o otimismo domina até que mais jogadas cheguem.

Para um fluxo de recompensas determinístico de dois períodos com $r_0 = 10$, $r_1 = 20$ e fator de desconto $\beta = 0{,}5$, parar após um período dá índice 10, enquanto continuar dois períodos dá
$$\frac{10 + 0{,}5 \times 20}{1 + 0{,}5} = \frac{20}{1{,}5} \approx 13{,}33.$$
O índice de Gittins é $\max(10, 13{,}33) = 13{,}33$.

Para uma comparação UCB de dois braços, suponha que o braço 1 tenha média empírica 50 com $n_1 = 10$ jogadas, o braço 2 tenha média 45 com $n_2 = 40$ jogadas e horizonte $T = 1000$. Os bônus são $\sqrt{2 \times 6{,}9078/10} \approx 1{,}1754$ e $\sqrt{2 \times 6{,}9078/40} \approx 0{,}5877$, dando pontuações 51,1754 e 45,5877 com diferença 5,5877 a favor do braço 1.

## Contraexemplo

O teorema do índice de Gittins falha para bandits de horizonte finito sem desconto. Suponha que dois braços sejam determinísticos, mas um tenha uma recompensa inicial alta e outro tenha uma recompensa posterior maior descoberta apenas por amostragem sequencial, com exatamente $T$ jogadas restantes. A escolha ótima de horizonte finito pode depender do horizonte restante e dos estados de todos os outros braços, de modo que nenhum índice único, independente do horizonte e dos outros braços, reproduz a política ótima. O índice de Gittins é um resultado de horizonte infinito com desconto, não uma solução universal de horizonte finito.

Um segundo contraexemplo é usar bônus de confiança UCB sem hipóteses de recompensas limitadas ou subgaussianas. Para distribuições de recompensa de cauda pesada com variância infinita, o limite de Hoeffding e a garantia padrão de arrependimento do UCB não se aplicam; as médias empíricas podem flutuar descontroladamente e o bônus pode ser insuficiente. Braços correlacionados também quebram a ideia de confiança independente, porque observar um braço fornece informação sobre outro que o UCB ignora.

## Erros comuns

Os estudantes frequentemente confundem o índice UCB com a média empírica, esquecendo o bônus de exploração, ou confundem o bônus com o erro padrão de uma média amostral. O bônus do UCB1 é $\sqrt{2\ln T/n}$ e cresce lentamente com o horizonte e diminui como o inverso da raiz quadrada das jogadas, não apenas $1/\sqrt n$.

Outro erro comum trata o índice de Gittins como a recompensa imediata ou como a soma descontada das recompensas. Ele é uma razão entre a recompensa descontada esperada e o tempo descontado esperado, de modo que tem unidades de recompensa por período e é igual à recompensa média da melhor regra de parada. Os estudantes também trocam $\beta$ e $1-\beta$ no denominador de dois períodos; o tempo descontado esperado ao longo de dois períodos é $1+\beta$, não $1-\beta$.

## Conceitos relacionados

Os índices de Gittins e os algoritmos UCB resolvem o problema de exploração do bandit com múltiplos braços usando programação dinâmica e desigualdades de concentração. Eles se conectam à parada ótima por meio do cálculo do índice, à teoria da decisão bayesiana por meio dos estados posteriores e ao aprendizado por reforço por meio do otimismo diante da incerteza.
