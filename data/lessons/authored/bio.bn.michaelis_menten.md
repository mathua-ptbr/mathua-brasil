# Cinética enzimática de Michaelis-Menten e a aproximação do estado quase estacionário

Reações catalisadas por enzimas frequentemente apresentam uma velocidade hiperbólica que é de primeira ordem em relação ao substrato em baixas concentrações e satura em altas concentrações. Michaelis e Menten explicaram isso com um complexo enzima-substrato e a aproximação do estado quase estacionário. A lei de velocidade resultante introduz dois parâmetros: a velocidade máxima e a constante de Michaelis.

## Hipóteses do modelo

Sejam $E$ a enzima livre, $S$ o substrato, $ES$ o complexo enzima-substrato e $P$ o produto. O mecanismo é $E+S\rightleftharpoons ES$ com associação $k_1$ e dissociação $k_{-1}$, seguido de $ES\to E+P$ com taxa catalítica $k_2$. A enzima total $E_T=E+ES$ é conservada. A aproximação do estado quase estacionário supõe $d[ES]/dt\approx 0$ porque o complexo se renova muito mais rapidamente do que a concentração de substrato varia, e a formação de produto é irreversível. O substrato está em grande excesso em relação à enzima, de modo que $[S]$ pode ser tratado como um parâmetro durante a formação do complexo.

## Dedução

### Mecanismo de Michaelis-Menten e a QSSA

As equações de ação das massas são $d[ES]/dt=k_1[E][S]-(k_{-1}+k_2)[ES]$ e $d[P]/dt=k_2[ES]$. Com $[E]=E_T-[ES]$, a QSSA impõe $d[ES]/dt=0$: $k_1(E_T-[ES])[S]=(k_{-1}+k_2)[ES]$. Resolvendo, obtém-se $[ES]=\frac{E_T[S]}{(k_{-1}+k_2)/k_1+[S]}$. Defina $K_m=\frac{k_{-1}+k_2}{k_1}$ e $V_{\max}=k_2E_T$. Então $[ES]=\frac{E_T[S]}{K_m+[S]}$ e a velocidade é $v=k_2[ES]=\frac{V_{\max}[S]}{K_m+[S]}$. A QSSA é válida quando $E_T\ll [S]+K_m$, uma condição padrão de excesso de enzima.

## Lei de velocidade e saturação pelo substrato

A velocidade de Michaelis-Menten é $v(S)=\frac{V_{\max}S}{K_m+S}$ para $S\ge 0$. Em $S=0$ a velocidade é zero. Quando $S\to\infty$ o denominador é dominado por $S$ e $v\to V_{\max}$, de modo que a reação satura porque toda a enzima está na forma de complexo. Em $S=K_m$ a velocidade é $V_{\max}/2$, o que define operacionalmente a constante de Michaelis. Quando $S\ll K_m$, $v\approx \frac{V_{\max}}{K_m}S$, de primeira ordem em relação ao substrato; quando $S\gg K_m$, $v\approx V_{\max}$, de ordem zero em relação ao substrato. A inclinação inicial em baixo substrato é $V_{\max}/K_m$, uma medida da eficiência catalítica.

## Invertendo a lei de velocidade para obter Km

Dada uma velocidade medida $v$ em um substrato conhecido $S$ e um $V_{\max}$ conhecido, resolva $v=\frac{V_{\max}S}{K_m+S}$ para $K_m$. Multiplicando, obtém-se $vK_m+vS=V_{\max}S$, logo $vK_m=(V_{\max}-v)S$ e $K_m=S\left(\frac{V_{\max}}{v}-1\right)$. Essa inversão exige $0<v<V_{\max}$: se $v=V_{\max}$ a medição satura e não pode identificar $K_m$, enquanto se $v>V_{\max}$ os dados são inconsistentes com o modelo. Para uma fração desejada $f=v/V_{\max}\in(0,1)$ o substrato necessário é $S=K_m\frac{f}{1-f}$, que diverge quando $f\to 1$.

## Exemplo resolvido

Suponha $V_{\max}=120$ unidades por minuto, $K_m=4$ mM e $S=12$ mM. Então $v=\frac{120\cdot 12}{4+12}=\frac{1440}{16}=90$ unidades por minuto, o que é 75 por cento de $V_{\max}$. Por outro lado, para operar a 60 por cento de $V_{\max}$ o substrato necessário é $S=K_m\cdot\frac{0,6}{0,4}=4\cdot 1,5=6$ mM. Se um experimento mede $v=80$ em $S=12$ com $V_{\max}=120$, o $K_m$ inferido é $K_m=12(120/80-1)=12\cdot 0,5=6$ mM. Em $S=0,4$ mM, bem abaixo de $K_m=4$, a velocidade é $120\cdot 0,4/4,4\approx 10,91$, próxima da estimativa linear $(V_{\max}/K_m)S=30\cdot 0,4=12$.

## Contraexemplo e limitações

A lei de Michaelis-Menten supõe um único substrato, ausência de cooperatividade, formação irreversível de produto e QSSA rápida. Se o substrato for substancialmente consumido durante a medição ou se a concentração de enzima for comparável à de substrato, a QSSA falha e o sistema completo de ação das massas com $E_T$ deve ser resolvido. Se uma enzima tiver múltiplas subunidades com ligação cooperativa, a curva de velocidade é sigmoide e uma função de Hill se ajusta melhor do que uma hipérbole. Inibição pelo produto ou formação reversível de produto também exige termos adicionais. Por fim, a velocidade inicial deve ser medida antes que o produto se acumule, porque $v$ não é constante à medida que o substrato diminui.

### Erro comum

Os estudantes frequentemente chamam $K_m$ de concentração de substrato na qual a velocidade é máxima; ela é a concentração na metade da velocidade máxima $V_{\max}/2$. Outro erro é escrever $v=V_{\max}S/(K_m+S)$ com $S$ como porcentagem ou com $K_m$ em mg em vez de unidades de concentração compatíveis. Ao inverter para $K_m$, podem usar $K_m=S(v/V_{\max}-1)$ e obter um valor negativo por erro de sinal; a expressão correta é $K_m=S(V_{\max}/v-1)$.

## Conceitos relacionados

Esta aula se baseia na cinética de ação das massas e na aproximação do estado quase estacionário. Ela conduz à inibição enzimática, à cooperatividade de Hill e a modelos de quimiostato.
