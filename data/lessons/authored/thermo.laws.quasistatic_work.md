# Trabalho quasistático e diagramas indicadores

Quando um gás se expande contra um pistão móvel lentamente o suficiente para que a pressão permaneça espacialmente uniforme em todo o cilindro a cada instante, a sequência de estados de equilíbrio traça uma curva suave no plano pressão-volume ($P$-$V$). Essa curva é um diagrama indicador e a área com sinal sob ela é igual à energia mecânica transferida pelo sistema para a sua vizinhança. O trabalho depende de todo o caminho percorrido, e não apenas dos estados inicial e final.

## Trabalho de expansão e compressão isobárica

Para um processo quasistático a pressão constante $P$, a pressão sai da integral do trabalho:
$$W = \int_{V_1}^{V_2} P\,dV = P(V_2 - V_1).$$
Se o gás se expande ($V_2 > V_1$), $W > 0$, pois o sistema transfere energia para fora. Se for comprimido ($V_2 < V_1$), $W < 0$. Ao longo de um trecho isocórico (volume constante) em que $dV = 0$, o trabalho de fronteira é identicamente nulo, independentemente de quanto a pressão varie.

## Trabalho em caminho linear no diagrama indicador P-V

Quando a pressão varia linearmente de $(V_1, P_1)$ até $(V_2, P_2)$, a área sob o segmento de reta é um trapézio:
$$W = \int_{V_1}^{V_2} P(V)\,dV = \frac{1}{2}(P_1 + P_2)(V_2 - V_1).$$
Dois caminhos diferentes entre $(V_1, P_1)$ e $(V_2, P_2)$ delimitam áreas diferentes, provando matematicamente que a diferencial $\delta W = P\,dV$ é uma diferencial inexata, e não a variação de alguma função de estado.

## Trabalho líquido cíclico a partir de laços fechados no diagrama indicador

Um ciclo termodinâmico retorna o sistema ao seu estado de equilíbrio inicial, formando um laço fechado no diagrama $P$-$V$. Somando os trabalhos com sinal ao longo de cada trecho, obtém-se a área delimitada:
$$W_{\text{cycle}} = \oint P\,dV.$$
Um laço no sentido horário produz trabalho líquido positivo ($W_{\text{cycle}} > 0$, uma máquina térmica), pois a expansão ocorre a pressão mais alta do que a compressão. Um laço no sentido anti-horário tem $W_{\text{cycle}} < 0$, exigindo trabalho líquido de entrada (um refrigerador ou bomba de calor).

## Definição

O **trabalho de fronteira quasistático** realizado *por* um sistema hidrostático é definido como $W = \int_{V_1}^{V_2} P\,dV$ (unidade SI: joule, $\text{J} = \text{Pa}\cdot\text{m}^3$; dimensão $\text{M L}^2\text{T}^{-2}$). O símbolo $\delta W$ denota uma transferência infinitesimal dependente do caminho, associada à convenção da primeira lei $\Delta U = Q - W$. A fórmula $P\,dV$ exige equilíbrio mecânico na fronteira móvel, de modo que a pressão externa seja igual à pressão interna do gás $P$.

## Dedução

Considere um fluido em um cilindro de área de seção transversal $A$ fechado por um pistão sem atrito. O fluido exerce força $F = P A$ sobre a face do pistão. Se o pistão se desloca para fora por um deslocamento infinitesimal $dx$ de forma quasistática, o trabalho mecânico realizado pelo fluido é
$$\delta W = F\,dx = (PA)\,dx = P\,(A\,dx) = P\,dV.$$
Como o volume varrido é $dV = A\,dx$ independentemente da geometria do recipiente (a mesma dedução vale para uma superfície deformável arbitrária via $\iint P\,\mathbf{n}\cdot d\mathbf{r}\,dA = P\,dV$), integrar ao longo de qualquer curva quasistática $\gamma$ no plano $P$-$V$ fornece $W[\gamma] = \int_{\gamma} P\,dV$.

## Exemplo resolvido

Um gás sofre uma expansão linear quasistática de $V_1 = 0,020\text{ m}^3$, $P_1 = 120\text{ kPa}$ até $V_2 = 0,050\text{ m}^3$, $P_2 = 240\text{ kPa}$. Calcule o trabalho realizado pelo gás.

Usando a fórmula da área do trapézio com $P_1 = 1,20 \times 10^5\text{ Pa}$ e $P_2 = 2,40 \times 10^5\text{ Pa}$:
$$W = \frac{1}{2}(1,20 \times 10^5 + 2,40 \times 10^5)\text{ Pa} \times (0,050 - 0,020)\text{ m}^3 = (1,80 \times 10^5\text{ Pa})(0,030\text{ m}^3) = 5400\text{ J}.$$
Verificação dimensional: $\text{Pa}\cdot\text{m}^3 = (\text{N/m}^2)\cdot\text{m}^3 = \text{N}\cdot\text{m} = \text{J}$. Como $V_2 > V_1$, o sinal positivo confirma o trabalho líquido realizado pelo gás.

## Casos limites e validade

No limite isocórico $V_2 \to V_1$, $\Delta V \to 0$ e $W \to 0$, mesmo para variações de pressão arbitrariamente grandes. No limite oposto de expansão rápida, a expansão livre contra o vácuo ($P_{\text{ext}} = 0$), o gás não está em equilíbrio mecânico durante a expansão, de modo que $\int P_{\text{int}}\,dV$ é inválido; o trabalho real realizado contra a vizinhança é $W = \int P_{\text{ext}}\,dV = 0$, ainda que $V$ aumente. De modo semelhante, o atrito do pistão acrescenta dissipação irreversível não capturada apenas por $P\,dV$.

### Erro comum

Aplicar $W = \int P_{\text{gas}}\,dV$ a uma expansão livre rápida para uma câmara evacuada produz falsamente um trabalho positivo. A expressão $P\,dV$ usando a pressão interna do gás aplica-se apenas a processos quasistáticos em que $P_{\text{gas}} = P_{\text{ext}}$ a cada instante.

## Conceitos relacionados

Esta aula se apoia em Equação de estado do gás ideal e Integrais definidas e área. Ela prepara diretamente para Calor, energia interna e a primeira lei.
