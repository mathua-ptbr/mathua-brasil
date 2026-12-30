# Políticas de substituição em bloco e de inspeção

A substituição em bloco substitui todos os itens de um grupo em intervalos fixos de calendário $T$, independentemente de itens individuais terem falhado nesse meio-tempo. As políticas de inspeção verificam periodicamente os equipamentos para detectar falhas que não se anunciam por si mesmas. Ambas são cronogramas de manutenção preventiva cujo desempenho econômico é medido pelo custo de longo prazo por unidade de tempo. Blocos fixos simplificam o planejamento e o compartilhamento de peças de reposição, mas podem desperdiçar vida útil remanescente, enquanto as inspeções trocam o custo de inspeção pelo tempo de parada decorrente de falhas não detectadas.

## Definição e notação

Na substituição em bloco, um grupo de itens idênticos é substituído a cada $T$ períodos. A substituição preventiva do bloco custa $c_p$ e quaisquer falhas entre substituições programadas incorrem em custo de reparo ou falha $c_f$ cada. Se $f$ é o número esperado de falhas durante um bloco, o custo esperado por bloco é $c_p + c_f f$ e o custo de longo prazo por período é
$$c_{\text{block}}(T) = \frac{c_p + c_f f}{T}.$$
Quando as falhas ocorrem como um processo de Poisson com taxa $\lambda$ por período, as falhas esperadas em um bloco de comprimento $T$ são $f = \lambda T$, o que dá $c_{\text{block}} = c_p/T + c_f \lambda$; aumentar $T$ sempre reduz o termo preventivo quando a taxa de falha é constante, enquanto o custo de falha por período é constante.

Para inspeções programadas em um horizonte finito $H$, as inspeções ocorrem nos tempos $T, 2T, \dots$ que não excedem $H$. O número de inspeções é $\lfloor H/T \rfloor$ e o custo total de inspeção, com custo $c_i$ por inspeção, é
$$\lfloor H/T \rfloor c_i.$$
De modo análogo, substituições preventivas a cada $T$ períodos ao longo do horizonte $H$ custam $\lfloor H/T \rfloor c_p$.

## Hipóteses e dedução

A substituição em bloco pressupõe que a substituição restaura os itens à condição de tão bom quanto novo, que os intervalos de bloco são determinísticos e conhecidos, que todos os itens do bloco são substituídos simultaneamente, que os custos de falha são aditivos e que não há economias de escala além do agendamento em bloco. A fórmula simples de contagem de falhas $c_{\text{block}} = (c_p + c_f f)/T$ pressupõe independência entre a expectativa de custo do bloco e o comprimento do intervalo, no sentido de que $f$ é o número esperado de falhas por bloco; se as falhas seguem um processo de renovação com envelhecimento, $f$ depende de forma não linear de $T$ e deve ser calculado a partir da distribuição de vida útil. As políticas de inspeção pressupõem que as inspeções detectam perfeitamente as falhas, que os custos de parada são proporcionais ao atraso ou contados por falha e que os intervalos de inspeção são fixados com antecedência.

A dedução da taxa de custo do bloco é a renovação-recompensa aplicada a ciclos de bloco determinísticos. Cada bloco de comprimento $T$ incorre em custo esperado $c_p + c_f f$, de modo que o custo médio de longo prazo por período é o custo esperado do bloco dividido pelo comprimento do bloco $T$. Para taxa de falha constante, as falhas formam um processo de Poisson por ausência de memória, superposição ou intervalos exponenciais entre chegadas, de modo que o número de falhas em intervalos disjuntos é independente e a contagem esperada em um comprimento $T$ é igual a $\lambda T$. Então
$$c_{\text{block}}(T) = \frac{c_p + c_f \lambda T}{T} = \frac{c_p}{T} + c_f \lambda.$$
Essa expressão decresce até a constante $c_f \lambda$ quando $T \to \infty$, refletindo que, com risco constante, a substituição preventiva em bloco adiciona custo sem reduzir a taxa de falha; com taxa de falha crescente, a substituição em bloco pode reduzir falhas e produzir um ótimo interior.

Para contagens de inspeção em horizonte finito, os tempos programados são múltiplos positivos de $T$: $T, 2T, \dots, mT$ com $mT \le H < (m+1)T$. Assim, $m = \lfloor H/T \rfloor$ e o custo total é $m c_i$. Essa fórmula do piso conta inspeções estritamente após o tempo zero e em ou antes de $H$. Se uma inspeção no tempo zero também for realizada, a contagem aumenta em um; as convenções devem ser declaradas explicitamente.

## Algoritmo e exemplo resolvido

Para um horizonte finito, calcule $\lfloor H/T \rfloor$ e multiplique pelo custo por evento para inspeções ou substituições preventivas. Para substituição em bloco em horizonte infinito, calcule as falhas esperadas por bloco a partir do modelo de falha, forme o custo esperado por bloco e divida pelo comprimento do bloco. Para otimizar $T$ sobre valores candidatos, avalie a taxa de custo em uma grade ou derive quando $f(T)$ for diferenciável; para taxa de falha constante, verifique se reduzir $T$ alguma vez ajuda e, para risco crescente, equilibre $c_p/T$ contra o decrescente $f(T)/T$.

Exemplo resolvido. Uma política de substituição em bloco substitui todos os itens a cada $T = 12$ períodos. A substituição preventiva custa $c_p = 120$ e $f = 3$ falhas esperadas ocorrem durante um bloco, a um custo $c_f = 80$ cada. O custo esperado por bloco é $120 + 80 \times 3 = 360$, de modo que o custo médio de longo prazo por período é
$$\frac{360}{12} = 30{,}00 \text{ por período}.$$

Uma política de inspeção verifica o equipamento a cada $T = 15$ períodos ao longo de um horizonte $H = 100$, com custo de inspeção $c_i = 40$ cada. As inspeções ocorrem em $15, 30, 45, 60, 75, 90$, o que dá $\lfloor 100/15 \rfloor = 6$ inspeções, para um custo total de
$$6 \times 40 = 240.$$
Um cronograma de substituição preventiva em bloco ao longo do mesmo horizonte, com intervalo $T = 20$ e custo $c_p = 50$, tem $\lfloor 100/20 \rfloor = 5$ substituições, custando
$$5 \times 50 = 250.$$

## Contraexemplo

A substituição em bloco pode ser mais cara do que a substituição por idade quando os itens têm taxas de falha crescentes e as falhas são caras. Suponha que um componente se desgaste de forma previsível, de modo que substituí-lo pouco antes da falha evita a maior parte do custo de falha. A substituição em bloco com um intervalo longo deixa muitas unidades falharem antes que o bloco termine, enquanto encurtar o bloco substitui muitas unidades ainda saudáveis e paga o custo preventivo repetidamente. A substituição por idade substitui cada unidade em sua própria idade ótima e pode explorar a curva de risco que a substituição em bloco ignora.

Um segundo contraexemplo é usar a fórmula simples $c_{\text{block}} = c_p/T + c_f \lambda$ quando a taxa de falha não é constante. Para um risco em banheira ou de Weibull, as falhas dentro de um bloco não ocorrem como um processo de Poisson e $f \neq \lambda T$; ignorar o envelhecimento pode recomendar um intervalo de bloco excessivamente longo que causa falhas excessivas. De modo análogo, contar inspeções com $\lceil H/T \rceil$ em vez de $\lfloor H/T \rfloor$ superestima o custo quando $H$ não é múltiplo de $T$; para $H=100$ e $T=15$, o teto dá 7, enquanto os tempos programados de 15 a 90 dão 6 (o tempo 105 excede o horizonte).

## Erros comuns

Os estudantes frequentemente confundem custo por ciclo com custo por unidade de tempo e esquecem de dividir o custo esperado do bloco pelo comprimento do bloco $T$. Outro erro comum é contar um custo de falha em cada fim de bloco programado mesmo quando a substituição preventiva é realizada, ou omitir os custos de falha entre blocos.

Um erro frequente é usar o teto em vez do piso para cronogramas em horizonte finito e contar uma inspeção além do horizonte. Na otimização da substituição em bloco, os estudantes supõem que o intervalo mais longo possível é sempre o melhor, mesmo quando o risco aumenta com a idade e as falhas se tornam mais frequentes. Por fim, misturar convenções sobre se o tempo zero é um instante de inspeção altera as contagens em um e deve ser tratado explicitamente.

## Conceitos relacionados

As políticas de substituição em bloco e de inspeção baseiam-se no teorema da renovação-recompensa e nas distribuições de vida útil da confiabilidade. Elas se conectam à substituição por idade, em que cada unidade é substituída em uma idade escolhida em vez de em blocos comuns, e à manutenção com revisão periódica e ao planejamento de peças de reposição sob horizontes finitos.
