# Teorema da recompensa de renovação e substituição por idade

Processos de renovação modelam sistemas que retornam a um estado estatisticamente novo após tempos de vida aleatórios. O teorema da recompensa de renovação afirma que a recompensa média de longo prazo por unidade de tempo é igual à recompensa esperada por ciclo dividida pelo comprimento esperado do ciclo, desde que os ciclos sejam independentes e identicamente distribuídos. A substituição por idade aplica esse teorema a decisões de manutenção que substituem uma unidade em uma idade fixa ou em caso de falha, trocando o custo preventivo pelo custo de falha.

## Definição e notação

Sejam $L_1, L_2, \dots$ comprimentos de ciclo ou intervalos entre chegadas independentes e identicamente distribuídos, positivos, com média finita $\mathbb{E}[L] > 0$. Em cada época de renovação $k$, uma recompensa $R_k$ é obtida com média finita $\mathbb{E}[R]$, em que os pares $(L_k, R_k)$ são independentes e identicamente distribuídos entre os ciclos. O teorema da recompensa de renovação afirma que a taxa de recompensa de longo prazo é, quase certamente,
$$\lim_{t \to \infty} \frac{\text{recompensa total até } t}{t} = \frac{\mathbb{E}[R]}{\mathbb{E}[L]}.$$
Para um intervalo de renovação determinístico $L$ e recompensa $R$, até o horizonte de tempo $t$ o número de renovações concluídas é $\lfloor t/L \rfloor$ e a recompensa acumulada é $\lfloor t/L \rfloor R$.

Na substituição por idade, uma unidade é substituída preventivamente na idade $T$ se sobreviver até lá, ou na falha se falhar antes. Seja $q \in (0,1)$ a probabilidade de sobreviver a um período, independente entre períodos. A probabilidade de sobreviver a $T$ períodos é $q^T$, então a probabilidade de falha antes de $T$ é $1-q^T$. Se a substituição preventiva custa $c_p$ e a substituição por falha custa $c_f$, o custo esperado por ciclo é
$$\mathbb{E}[C] = c_f(1-q^T) + c_p q^T.$$
O comprimento esperado do ciclo em períodos é
$$\mathbb{E}[\tau] = \sum_{t=0}^{T-1} q^t = \frac{1 - q^T}{1 - q},$$
de modo que o custo médio de substituição de longo prazo por período é $\mathbb{E}[C]/\mathbb{E}[\tau]$.

## Hipóteses e dedução

O teorema da recompensa de renovação pressupõe que os comprimentos de ciclo e as recompensas são independentes e identicamente distribuídos entre os ciclos, que os comprimentos de ciclo são positivos com média finita $> 0$ e que a recompensa absoluta esperada é finita. Pressupõe que as recompensas são contadas nas épocas de renovação ou linearmente dentro dos ciclos de forma estacionária. A substituição por idade pressupõe que a distribuição do tempo de vida é conhecida, que as substituições restauram uma unidade nova com distribuição de tempo de vida idêntica e independente, que os custos são constantes e que não há desconto.

A demonstração do teorema da recompensa de renovação usa a lei forte dos grandes números. Seja $N(t)$ o número de renovações concluídas até o tempo $t$. Então a recompensa total até o tempo $t$ é $\sum_{k=1}^{N(t)} R_k$, a menos de uma recompensa parcial de ciclo desprezível, e o tempo total é $\sum_{k=1}^{N(t)} L_k$ mais o tempo residual. Dividindo numerador e denominador por $N(t)$, obtém-se
$$\frac{\sum_{k=1}^{N(t)} R_k}{\sum_{k=1}^{N(t)} L_k} \to \frac{\mathbb{E}[R]}{\mathbb{E}[L]}$$
pela lei dos grandes números, e o índice aleatório $N(t) \to \infty$ quando $t \to \infty$ permite passar o limite. Assim, a recompensa média no tempo converge para a razão das esperanças, e não para a esperança da razão $R/L$.

Na substituição por idade, o ciclo termina em $\min(T_\text{falha}, T)$. Sobreviver a $T$ períodos significa que a unidade atinge a substituição planejada e custa $c_p$; a falha em um dos primeiros $T$ períodos custa $c_f$. O número esperado de períodos de duração é a soma, para $t = 0, \dots, T-1$, da probabilidade de que a unidade sobreviva além do período $t$, que é $\sum_{t=0}^{T-1} q^t$. Dividir o custo esperado do ciclo pelo comprimento esperado do ciclo fornece a taxa de custo pela recompensa de renovação.

## Algoritmo e exemplo resolvido

Para ciclos determinísticos, calcule as renovações concluídas $\lfloor t/L \rfloor$ e multiplique pela recompensa por renovação. Para a recompensa de renovação estocástica, calcule separadamente a recompensa esperada por ciclo e o comprimento esperado do ciclo usando somas de probabilidade geradoras e, em seguida, divida. Para a substituição por idade, calcule a probabilidade de sobrevivência $q^T$, o custo esperado do ciclo, o comprimento esperado do ciclo como uma soma geométrica truncada e sua razão; compare idades candidatas $T$ para minimizar o custo de longo prazo.

Exemplo resolvido. Um ciclo de revisão de uma máquina se repete de forma independente, rendendo recompensa $R = 300$ a cada renovação e durando, em média, $L = 25$ períodos. A taxa de longo prazo pela recompensa de renovação é
$$\frac{R}{L} = \frac{300}{25} = 12{,}00 \text{ unidades de recompensa por período}.$$

Para uma política de substituição por idade, suponha que a substituição preventiva custa $c_p = 40$, a substituição por falha custa $c_f = 400$, a idade de substituição é $T = 3$ períodos e a probabilidade de sobrevivência em cada período é $q = 0{,}90$. A sobrevivência a três períodos tem probabilidade $0{,}90^3 = 0{,}7290$. O custo esperado por ciclo é
$$400(1 - 0{,}7290) + 40(0{,}7290) = 400 \times 0{,}2710 + 40 \times 0{,}7290 = 108{,}40 + 29{,}16 = 137{,}56.$$
O comprimento esperado do ciclo é
$$\frac{1 - 0{,}7290}{1 - 0{,}90} = \frac{0{,}2710}{0{,}10} = 2{,}7100 \text{ períodos}.$$
A taxa de custo de substituição de longo prazo é
$$\frac{137{,}56}{2{,}7100} \approx 50{,}76 \text{ unidades de custo por período}.$$

Para renovações determinísticas com recompensa $R = 25$ a cada $L = 15$ períodos, a recompensa acumulada até o tempo $t = 100$ é
$$\left\lfloor \frac{100}{15} \right\rfloor \times 25 = 6 \times 25 = 150.$$

## Contraexemplo

O teorema da recompensa de renovação falha se os comprimentos de ciclo não forem identicamente distribuídos ou se as recompensas dependerem do tempo de calendário em vez do índice do ciclo. Suponha que um contratante substitua uma peça após cada falha e que as peças venham de lotes com qualidade crescente, de modo que os ciclos posteriores sejam mais longos e mais baratos. Fazer a média entre ciclos iniciais curtos e caros e ciclos posteriores longos e baratos não é igual a $\mathbb{E}[R]/\mathbb{E}[L]$ de qualquer distribuição estacionária única; a média temporal de longo prazo é dominada pelos ciclos posteriores mais longos. O teorema exige estacionariedade ou regeneração com ciclos idênticos.

Um segundo contraexemplo diz respeito ao uso da taxa de recompensa errada quando custo e comprimento estão correlacionados dentro de um ciclo. Se falhas caras tendem a ocorrer em ciclos mais curtos ou substituições preventivas mais baratas tendem a ocorrer em ciclos mais longos, a taxa de longo prazo é a recompensa esperada dividida pelo comprimento esperado, e não a média das razões por ciclo $R_k/L_k$. Por efeitos do tipo Jensen, esses valores diferem. Por exemplo, um ciclo que tem sempre comprimento zero com recompensa alta é descartado pela positividade, mas diferentes razões de ciclo ponderadas pelo tempo produzem a razão das esperanças.

## Erros comuns

Os estudantes frequentemente dividem o custo por ciclo pelo comprimento por ciclo de forma incorreta ou usam o comprimento médio do ciclo na unidade errada. Converta numerador e denominador para as mesmas unidades de período e lembre-se de que $\mathbb{E}[\tau]$ é o comprimento esperado, e não a idade máxima $T$ nem a média da distribuição do tempo de falha.

Outro erro na substituição por idade é omitir a soma geométrica do comprimento esperado do ciclo e substituí-la por $T$, o que superestima o comprimento do ciclo porque muitas unidades falham antes de $T$. Os estudantes também usam $q^T$ como probabilidade de falha em vez de probabilidade de sobrevivência, invertendo os pesos dos custos preventivo e de falha. Por fim, na contagem de renovações determinísticas, usam teto em vez de piso para as renovações concluídas até o tempo $t$; no tempo exatamente $t = mL$, ocorre uma renovação no ponto final, mas o piso conta $m$ ciclos concluídos.

## Conceitos relacionados

O teorema da recompensa de renovação conecta a teoria da renovação e o custo médio de longo prazo à confiabilidade e à otimização de manutenção. A substituição por idade o estende a decisões que equilibram custos preventivos e de falha, e a substituição em bloco aplica contabilidade de ciclo semelhante com cronogramas de substituição fixos. Modelos de tempo de vida de Weibull convertem formas de taxa de falha em probabilidades de sobrevivência $q^T$.
