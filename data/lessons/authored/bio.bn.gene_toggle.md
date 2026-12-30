# Interruptor genético do tipo toggle e bistabilidade transcricional

Um interruptor genético do tipo toggle consiste em dois genes que se reprimem mutuamente. Cada gene produz um repressor do promotor do outro, e cada proteína se degrada linearmente. Para cooperatividade e produção suficientemente fortes, o estado simétrico em que ambas as proteínas são iguais torna-se instável e dois estados assimétricos estáveis aparecem, dando um dispositivo de memória que pode se estabilizar em qualquer um dos estados alto-baixo.

## Hipóteses do modelo

Sejam $m_1(t),m_2(t)\ge 0$ as concentrações de duas proteínas repressoras. Cada gene é transcrito à taxa $\alpha/(1+(m_j/K)^n)$ em que $\alpha>0$ é a produção máxima, $K>0$ é o limiar de repressão, $n>0$ é o coeficiente de Hill e $j$ é o gene oposto. Ambas as proteínas se degradam à mesma taxa de primeira ordem $\delta>0$, de modo que $dm_1/dt=\frac{\alpha}{1+(m_2/K)^n}-\delta m_1$ e $dm_2/dt=\frac{\alpha}{1+(m_1/K)^n}-\delta m_2$. A transcrição e a tradução são agrupadas em uma única taxa de produção, a degradação é linear e não são incluídos atrasos, ruído nem ligação de ativadores.

## Equações do interruptor genético do tipo toggle

As equações do interruptor do tipo toggle são $\dot m_1=\frac{\alpha}{1+(m_2/K)^n}-\delta m_1$ e $\dot m_2=\frac{\alpha}{1+(m_1/K)^n}-\delta m_2$. A nulclina de $m_1$ é $m_1=f(m_2)=\frac{\alpha/\delta}{1+(m_2/K)^n}$, uma curva sigmoide decrescente. A nulclina de $m_2$ é a imagem espelhada $m_2=f(m_1)$. Os estados estacionários são as interseções das duas nulclinas. O estado simétrico $m_1=m_2=m^*$ sempre satisfaz $m^*=\frac{\alpha/\delta}{1+(m^*/K)^n}$. Defina as variáveis adimensionais $x=m^*/K$ e $A=\frac{\alpha}{\delta K}$. Então o ponto fixo simétrico satisfaz $x(1+x^n)=A$. Como o lado esquerdo é estritamente crescente em $x\ge 0$, existe um único ponto fixo simétrico para todo $A>0$.

## Estados estacionários simétricos e estabilidade

Linearize em torno do ponto fixo simétrico $m_1=m_2=m^*$. O jacobiano é $\begin{pmatrix}-\delta&f'(m^*)\\f'(m^*)&-\delta\end{pmatrix}$ em que $f'(m^*)<0$. Os autovalores são $-\delta+f'(m^*)$ e $-\delta-f'(m^*)$; o segundo é sempre negativo porque $f'<0$. O estado simétrico é estável se $-\delta+f'(m^*)<0$, isto é, $|f'(m^*)|<\delta$, e instável se $|f'(m^*)|>\delta$. Derivando $f$ usando $\alpha/\delta=m^*(1+x^n)$ obtém-se $|f'(m^*)|=\delta\frac{n x^n}{1+x^n}$. Portanto, o estado simétrico é instável exatamente quando $\frac{n x^n}{1+x^n}>1$. O módulo da derivada é o módulo da inclinação da nulclina em unidades de concentração de proteína.

## Dedução

### Limiar de bistabilidade

O início da bistabilidade ocorre quando o ponto fixo simétrico perde a estabilidade em $\frac{n x^n}{1+x^n}=1$. Resolvendo, obtém-se $(n-1)x^n=1$ e $x_*=(1/(n-1))^{1/n}$ para $n>1$. Substituindo em $A=x(1+x^n)$ obtém-se a produção adimensional crítica $A_c=\frac{n}{n-1}\left(\frac{1}{n-1}\right)^{1/n}$. Para $n=2$ isso se simplifica para $A_c=2\cdot 1^{1/2}=2$. Como $A=\alpha/(\delta K)$, a produção crítica é $\alpha_c=A_c\delta K$. Para $A<A_c$ o estado simétrico é estável e há um equilíbrio estável. Para $A>A_c$ o estado simétrico é instável e dois estados assimétricos estáveis aparecem, correspondendo ao gene 1 alto e gene 2 baixo ou o inverso. Uma cooperatividade de Hill $n$ maior diminui ligeiramente $A_c$ e torna a comutação mais abrupta.

## Exemplo resolvido

Tome $\delta=1$ por hora, $K=50$ e $n=2$. A produção adimensional crítica é $A_c=2$, então a taxa de produção crítica é $\alpha_c=2\cdot 1\cdot 50=100$ por hora. Se $\alpha=200>100$ o estado simétrico é instável e o toggle é bistável. No estado simétrico para $\alpha=200$, resolver $x(1+x^2)=200/(1\cdot 50)=4$ dá $x\approx 1{,}3797$ (pois $1{,}3797(1+1{,}9036)\approx 4{,}006$), logo $m^*=Kx\approx 69{,}0$. O módulo da inclinação nesse estado é $2x^2/(1+x^2)=2(1{,}9036)/(2{,}9036)\approx 1{,}311>1$, confirmando a instabilidade do estado simétrico. A produção em $x=1$ é $\frac{200}{1+1}=100$ por hora.

## Contraexemplo e limitações

O toggle simples ignora a dinâmica do mRNA, que adiciona atraso e pode causar oscilações em vez de bistabilidade estável. Ele também supõe genes idênticos e taxas de degradação iguais; produção ou degradação assimétricas deslocam o limiar e podem eliminar um dos dois estados estáveis. O ruído próximo ao estado simétrico instável pode alternar o sistema entre os estados, de modo que a bistabilidade determinística não implica memória permanente em uma célula pequena. Para $n=1$ não há limiar positivo porque $n/(n-1)$ diverge; um sistema de repressão mútua não cooperativa não pode produzir bistabilidade neste modelo. Por fim, a fórmula do limiar depende de agrupar transcrição e tradução em uma única taxa; separá-las altera o coeficiente de Hill efetivo e a escala de tempo.

### Erro comum

Os estudantes frequentemente supõem que qualquer repressão mútua produz bistabilidade. Para $n=1$ ou $A$ pequeno, o estado simétrico permanece estável e há apenas um estado estacionário. Outro erro é calcular a derivada da função de produção sem o fator $1/K$ ou comparar $|f'|$ com $\alpha$ em vez da taxa de degradação $\delta$, que têm unidades diferentes. Por fim, podem chamar o estado simétrico de instável sempre que $A>0$; o limiar é $A>A_c$.

## Conceitos relacionados

Esta aula se baseia na cooperatividade de Hill e na estabilidade unidimensional. Ela leva ao repressilator, aos circuitos genéticos sintéticos e à bistabilidade de destino celular.
