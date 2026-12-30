# Segunda lei da termodinâmica: Kelvin e Clausius

A primeira lei permite que a energia se mova em qualquer direção, desde que o total seja conservado; no entanto, na natureza o café esfria até a temperatura ambiente e o atrito transforma trabalho em calor, enquanto o inverso nunca acontece espontaneamente. A segunda lei introduz a direcionalidade termodinâmica ao impor limites fundamentais à conversão de energia térmica desordenada em trabalho mecânico organizado. Ela governa toda máquina térmica macroscópica, refrigerador e processo de transporte irreversível.

## Balanço de energia de uma máquina térmica e rendimento térmico

Uma máquina térmica cíclica absorve calor $Q_H > 0$ de um reservatório quente à temperatura $T_H$, realiza trabalho líquido $W > 0$ e rejeita calor $Q_C > 0$ para um reservatório frio à temperatura $T_C$. Como $\Delta U_{\text{cycle}} = 0$, a conservação de energia fornece $W = Q_H - Q_C$ e o **rendimento térmico** é
$$\eta = \frac{W}{Q_H} = 1 - \frac{Q_C}{Q_H}.$$

## Limites de impossibilidade de Kelvin-Planck e Clausius

Dois postulados empíricos equivalentes definem a segunda lei. O **enunciado de Kelvin-Planck** proíbe qualquer dispositivo cíclico cujo único efeito seja extrair calor de um único reservatório e convertê-lo completamente em trabalho ($\eta < 1$, logo $Q_C > 0$ estritamente). O **enunciado de Clausius** proíbe qualquer dispositivo cíclico cujo único efeito seja transferir calor de um corpo mais frio para um corpo mais quente sem fornecimento de trabalho externo.

## Fluxo espontâneo de calor e sinal da entropia

Quando o calor $Q > 0$ flui diretamente de um reservatório quente à temperatura $T_H$ para um reservatório frio à temperatura $T_C < T_H$, a variação total de entropia dos dois reservatórios é
$$\Delta S_{\text{tot}} = \frac{Q}{T_C} - \frac{Q}{T_H} = Q\left(\frac{1}{T_C} - \frac{1}{T_H}\right) > 0.$$
Inverter o fluxo de calor sem trabalho daria $\Delta S_{\text{tot}} < 0$, o que a segunda lei proíbe.

## Definição

O **rendimento térmico** $\eta = W / Q_H$ é adimensional ($0 \le \eta < 1$), em que $Q_H$, $Q_C$ e $W$ são magnitudes positivas em joules ($\text{J}$; dimensão $\text{M L}^2\text{T}^{-2}$) e $T_H > T_C > 0$ são temperaturas absolutas ($\text{K}$). A convenção de sinais para a substância de trabalho segue $\Delta U = Q_{\text{net}} - W$ com $Q_{\text{net}} = Q_H - Q_C$.

## Dedução

Para provar a equivalência dos enunciados de Kelvin-Planck e Clausius, suponha um dispositivo que viola Clausius e transfere calor $Q_C$ espontaneamente de $T_C$ para $T_H$ com fornecimento de trabalho nulo. Acople-o a uma máquina térmica comum que opera entre $T_H$ e $T_C$, absorve $Q_H$, rejeita $Q_C$ para o reservatório frio e fornece trabalho $W = Q_H - Q_C$. O reservatório frio experimenta transferência líquida de calor nula ($Q_C$ entra vindo da máquina e $Q_C$ sai pelo violador de Clausius). A máquina cíclica combinada extrai calor líquido $Q_H - Q_C$ apenas do reservatório quente e converte tudo em trabalho $W = Q_H - Q_C$, violando o enunciado de Kelvin-Planck. Reciprocamente, alimentar um refrigerador com o trabalho fornecido por um violador de Kelvin-Planck produz um violador de Clausius. Portanto, ambos os enunciados proíbem exatamente o mesmo conjunto de processos impossíveis.

## Exemplo resolvido

Uma usina absorve $Q_H = 800\text{ MJ}$ de calor por ciclo de uma caldeira a $T_H = 600\text{ K}$ e fornece $W = 240\text{ MJ}$ de trabalho mecânico, rejeitando calor para um rio a $T_C = 300\text{ K}$. Determine o calor rejeitado $Q_C$, o rendimento real $\eta$ e a variação total de entropia dos reservatórios por ciclo.

O balanço de energia fornece
$$Q_C = Q_H - W = 800\text{ MJ} - 240\text{ MJ} = 560\text{ MJ}, \qquad \eta = \frac{240\text{ MJ}}{800\text{ MJ}} = 0,30.$$
A variação total de entropia dos reservatórios é
$$\Delta S_{\text{tot}} = \frac{Q_C}{T_C} - \frac{Q_H}{T_H} = \frac{560 \times 10^6\text{ J}}{300\text{ K}} - \frac{800 \times 10^6\text{ J}}{600\text{ K}} = 1,867 \times 10^6 - 1,333 \times 10^6 = 5,33 \times 10^5\text{ J/K} > 0.$$
Verificação dimensional: $\text{J/K}$ para a entropia e $\text{MJ}/\text{MJ} = 1$ para $\eta$. Como $\Delta S_{\text{tot}} > 0$, o ciclo é irreversível e fisicamente permitido.

## Casos limites e validade

Quando $T_C \to T_H$, a transferência direta de calor se aproxima do equilíbrio e $\Delta S_{\text{tot}} = Q(1/T_C - 1/T_H) \to 0$; nenhum trabalho líquido pode ser extraído de um banho a temperatura única ($\eta \to 0$). No limite microscópico de sistemas muito pequenos (dezenas de moléculas em tempos curtos), flutuações estatísticas podem produzir breves trajetórias de entropia negativa quantificadas por teoremas de flutuação, embora a média do ensemble sempre satisfaça $\langle \Delta S_{\text{tot}} \rangle \ge 0$.

### Erro comum

Pensar que uma única expansão isotérmica não cíclica de um gás ideal (em que $Q = W$ e $\Delta U = 0$) viola o enunciado de Kelvin-Planck ignora a palavra crucial *cíclica*. Como o volume do gás aumentou, o sistema não retornou ao seu estado inicial; restaurá-lo exige trabalho de compressão e rejeição de calor.

## Conceitos relacionados

Esta aula se baseia em Calor, energia interna e a primeira lei. Ela leva diretamente ao ciclo de Carnot e rendimento reversível e às relações de salto de Rankine-Hugoniot e ondas de choque normais.
