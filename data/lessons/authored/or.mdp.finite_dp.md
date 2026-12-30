# Programação dinâmica com horizonte finito e recursão de Bellman

A programação dinâmica com horizonte finito resolve problemas de decisão sequencial ao longo de um número conhecido de estágios, trabalhando de trás para frente a partir do período terminal. Em cada estágio e estado, o planejador escolhe a ação que maximiza a recompensa imediata mais o valor esperado de continuação. A recursão de Bellman é o núcleo computacional desse princípio de indução retroativa.

## Definição e notação

Um processo de decisão de Markov com horizonte finito tem um conjunto finito de estados $S$, um conjunto finito de ações $A(s)$ disponíveis em cada estado $s \in S$, horizonte de $T \ge 1$ estágios e probabilidades de transição homogêneas no tempo $P(s' \mid s, a)$ e recompensas $r(s,a)$. Seja $V_t(s)$ a recompensa total esperada máxima obtenível partindo do estado $s$ com $t$ estágios restantes. O valor terminal é $V_0(s) = 0$, a menos que uma recompensa terminal seja especificada. A recursão de Bellman é
$$V_{t+1}(s) = \max_{a \in A(s)} \left[ r(s,a) + \sum_{s' \in S} P(s' \mid s, a) V_t(s') \right], \qquad t = 0,1,\dots,T-1.$$
Uma ação ótima no estágio com $t+1$ estágios restantes é qualquer ação que atinja o máximo. O valor ótimo a partir de um estado inicial $s_0$ com horizonte $T$ é $V_T(s_0)$.

## Hipóteses e dedução

A recursão pressupõe um espaço finito de estados e ações, transições de Markov dependendo apenas do estado e da ação atuais, recompensas aditivas, probabilidades de transição e recompensas conhecidas e otimização do valor esperado com neutralidade ao risco. Pressupõe que não há desconto dentro do horizonte finito, embora um fator de desconto possa multiplicar o termo de continuação, se desejado. Também pressupõe que o horizonte e a estrutura de recompensas são conhecidos de antemão.

A prova é por indução retroativa sobre os estágios restantes. Para $t = 0$, não restam decisões, então o valor é zero ou o pagamento terminal prescrito. Suponha que a fórmula valha para $t$ estágios. Com $t+1$ estágios restantes, escolha uma ação $a$; receba a recompensa imediata $r(s,a)$, transicione para o próximo estado aleatório $s'$ com probabilidade $P(s' \mid s, a)$ e então obtenha o valor esperado ótimo $V_t(s')$ a partir desse estado com $t$ estágios restantes. Como a decisão após observar $s'$ pode ser otimizada separadamente em cada estado, o melhor total esperado ao escolher $a$ é a expressão entre colchetes. Tomar o máximo sobre as ações disponíveis produz $V_{t+1}(s)$. Isso prova tanto a otimalidade da recursão quanto a existência de políticas ótimas de Markov determinísticas em cada estágio.

Um caso especial útil é uma recompensa determinística $r$ recebida a cada período por $T$ períodos com fator de desconto $\beta \in [0,1)$:
$$V_T = r + \beta r + \dots + \beta^{T-1}r = r\frac{1-\beta^T}{1-\beta}.$$
Para um único estado com duas ações e valores de continuação conhecidos, a recursão se reduz a comparar dois números $r_a + \beta V_{a}'$ e $r_b + \beta V_b'$.

## Algoritmo e exemplo resolvido

Inicialize $V_0(s)$ para cada estado. Para o estágio $t = 0, \dots, T-1$, calcule para cada estado $s$ o valor esperado de cada ação usando $V_t$ no lado direito e armazene o máximo em $V_{t+1}(s)$. Armazene a ação maximizadora para recuperar a política. Os valores do estágio $t$ devem permanecer intactos até que todos os valores do estágio $t+1$ sejam calculados, pois as atualizações são síncronas entre os estados. Após $T$ estágios, $V_T(s_0)$ é a recompensa esperada ótima e o retrocesso pelas ações argmax fornece uma política ótima.

Exemplo resolvido. Em um estado de horizonte finito, a ação A produz recompensa imediata $r_A = 12$ e valor de continuação $v_A = 30$, enquanto a ação B produz $r_B = 18$ e $v_B = 20$. Os valores de Bellman são
$$Q_A = 12 + 30 = 42, \qquad Q_B = 18 + 20 = 38,$$
então o valor ótimo é $\max(42, 38) = 42$ e a ação A é ótima.

Para um backup probabilístico com recompensa imediata $r = 5$, probabilidade $p = 60$ por cento do valor de continuação $V_1 = 40$ e 40 por cento do valor de continuação $V_2 = 20$, o valor esperado é
$$V = 5 + 0,60 \times 40 + 0,40 \times 20 = 5 + 24 + 8 = 37,00.$$

Para uma recompensa constante $r = 50$ recebida por $T = 4$ períodos com fator de desconto $\beta = 0,5$, a soma geométrica finita é
$$V_4 = 50 \frac{1 - 0,5^4}{1 - 0,5} = 50 \frac{0,9375}{0,5} = 93,75.$$

## Contraexemplo

Escolher a ação com a maior recompensa imediata ignora o valor de continuação. Suponha que a ação A dê recompensa imediata 5, mas leve a um valor de continuação 100, enquanto a ação B dê recompensa imediata 20, mas leve a um valor de continuação 0. A seleção míope escolhe B com total 20, enquanto a ação A dá 105 e é muito melhor. A recursão de Bellman combina recompensas imediatas e futuras; uma regra gulosa que examina apenas $r(s,a)$ não é ótima no sentido de Bellman.

Uma segunda falha é aplicar uma regra de política estacionária de horizonte infinito a um problema de horizonte finito sem acompanhar o tempo restante. Com horizonte finito, a ação ótima pode depender dos estágios restantes, pois o valor de continuação $V_t$ muda com $t$. Reutilizar uma única política calculada para recompensas estacionárias pode ser subótima perto do fim do horizonte.

## Erros comuns

Os estudantes frequentemente atualizam $V_{t+1}(s)$ no próprio lugar enquanto ainda o usam para outros estados no mesmo estágio, misturando efetivamente os estágios e quebrando a indução retroativa. Use vetores separados para valores antigos e novos ou atualize em uma ordem cuidadosa apenas quando o grafo de transição for acíclico e a direção for conhecida.

Outro erro comum é adicionar a recompensa imediata em toda transição, incluindo o estágio terminal, ou esquecer o pagamento terminal $V_0(s)$. Um terceiro erro é confundir uma continuação ponderada por probabilidades com uma média não ponderada dos valores do próximo estado; as probabilidades devem multiplicar $V_t(s')$ dentro do somatório antes de tomar o máximo.

## Conceitos relacionados

A programação dinâmica com horizonte finito baseia-se no princípio da otimalidade e na programação dinâmica ao longo de estágios sequenciais. Adicionar desconto e horizonte infinito produz processos de decisão de Markov descontados, resolvidos por iteração de valor ou iteração de política. Parada ótima e dimensionamento de lotes de estoque são recursões de Bellman com horizonte finito e conjuntos de ações específicos.
