# Estratégias evolutivamente estáveis

Uma estratégia evolutivamente estável é uma estratégia que não pode ser invadida por nenhuma estratégia mutante rara sob seleção natural. Para jogos simétricos de duas estratégias, uma estratégia pura é estável se vence um mutante ou empata e vence quando rara. Quando nenhuma estratégia pura é estável, uma estratégia mista pode ser evolutivamente estável, como no jogo falcão-pomba, em que a frequência estável de falcões equilibra o valor do recurso contra o custo de ferimento.

## Hipóteses do modelo

Considere um jogo simétrico com duas estratégias puras e pagamentos de aptidão $W(J,I)$ para um jogador que usa a estratégia $J$ contra um oponente que usa $I$. Uma estratégia $I$ é uma estratégia evolutivamente estável (EEE) se, para toda estratégia mutante $J\ne I$, ou $W(I,I)>W(J,I)$, ou $W(I,I)=W(J,I)$ e $W(I,J)>W(J,J)$. Para uma matriz $2\times 2$ $\begin{pmatrix}a&b\\c&d\end{pmatrix}$ em que a entrada $a_{ij}$ é o pagamento à estratégia de linha $i$ contra a estratégia de coluna $j$, a estratégia 1 é uma EEE pura se $a>c$ ou se $a=c$ e $b>d$. A população é infinita e bem misturada, com encontros aleatórios aos pares, e a estratégia é herdada. Estratégias mistas são interpretadas como uma população polimórfica na dinâmica do replicador ou como randomização individual com pagamento esperado igual.

## Definição de estratégia evolutivamente estável

Uma estratégia é EEE se um mutante raro não pode invadir uma população residente que usa essa estratégia. Para a estratégia pura $I$ e qualquer mutante $J\ne I$, o residente ganha $W(I,I)$, enquanto um mutante raro ganha $W(J,I)$ quando raro. Se $W(I,I)>W(J,I)$, o mutante perde e $I$ é estável contra $J$. Se os dois pagamentos forem iguais, o crescimento do mutante é neutro em primeira ordem e a condição de segunda ordem importa: quando o mutante se torna ligeiramente comum, ele encontra outros mutantes com frequência proporcional à sua raridade, e a comparação relevante é residente contra mutante $W(I,J)$ versus mutante contra mutante $W(J,J)$. Se $W(I,J)>W(J,J)$, o mutante ainda se sai pior no total e $I$ é EEE. Para a estratégia 1 na matriz $\begin{pmatrix}a&b\\c&d\end{pmatrix}$, isso diz que $a>c$ ou ($a=c$ e $b>d$).

## Dedução

### EEE mista no jogo falcão-pomba

No jogo falcão-pomba, dois indivíduos disputam um recurso de valor $V>0$. Se ambos jogam falcão, eles lutam e cada um obtém pagamento esperado $(V-C)/2$, em que $C>V$ é o custo de ferimento. Se um falcão encontra uma pomba, o falcão obtém $V$ e a pomba obtém 0. Se duas pombas se encontram, elas dividem o recurso e cada uma obtém $V/2$. A matriz de pagamentos é $\begin{pmatrix}(V-C)/2&V\\0&V/2\end{pmatrix}$. Nenhuma estratégia pura é uma EEE quando $C>V$: falcões podem invadir uma população de pombas porque $V>V/2$, e pombas podem invadir uma população de falcões porque $0>(V-C)/2$ quando $C>V$. Uma população mista com frequência de falcões $p$ iguala os pagamentos de falcão e pomba. O pagamento do falcão é $p(V-C)/2+(1-p)V$ e o pagamento da pomba é $p\cdot 0+(1-p)V/2$. Igualando-os, obtém-se $p(V-C)/2+V-pV=(1-p)V/2$. Resolvendo, chega-se a $p^*=V/C$. Nessa frequência, as duas estratégias têm aptidão igual e a população mista é evolutivamente estável.

## Aptidão de invasão e estabilidade

Para uma estratégia pura residente $A$ com pagamento $a$ contra si mesma, um mutante raro $B$ ganha pagamento $c$ contra o residente $A$. A aptidão de invasão do mutante raro é a diferença de pagamentos $c-a$. Se $c-a>0$, o mutante pode invadir e $A$ não é uma EEE; se $c-a<0$, o mutante não pode invadir. Quando $c-a=0$, a seleção de primeira ordem é neutra e o teste de segunda ordem compara $b$ (residente A contra mutante B) com $d$ (mutante B contra mutante B): o residente é estável se $b>d$. No equilíbrio misto interior de um jogo de anti-coordenação, a estabilidade é a mesma que a condição de sinal $a-b-c+d<0$ na dinâmica do replicador. A frequência $x^*=(d-b)/(a-b-c+d)$ é então uma EEE, porque nenhum mutante raro pode aumentar quando a população joga o equilíbrio misto.

## Exemplo resolvido

Considere um jogo falcão-pomba com valor do recurso $V=6$ e custo de ferimento $C=20$. A frequência mista de falcões na EEE é $p^*=V/C=6/20=0,3$, ou seja, 30 por cento de falcões e 70 por cento de pombas. Em $p=0,3$, o pagamento do falcão é $0,3(6-20)/2+0,7\cdot 6=0,3(-7)+4,2=-2,1+4,2=2,1$ e o pagamento da pomba é $0,7(6/2)=2,1$, iguais como esperado. Para uma matriz geral $\begin{pmatrix}2&10\\4&6\end{pmatrix}$ com estratégia residente 1 e estratégia mutante rara 2, a aptidão de invasão do mutante é $c-a=4-2=2>0$, então o mutante 2 pode invadir e a estratégia 1 não é uma EEE. O equilíbrio interior dessa matriz é $x^*=(d-b)/(a-b-c+d)=(6-10)/(2-10-4+6)=(-4)/(-6)=2/3$ com $a-b-c+d=-6<0$, então o estado misto é estável.

## Contraexemplo e limitações

O conceito de EEE é definido para disputas simétricas aos pares em uma população infinita bem misturada; em populações finitas ou estruturadas, probabilidades de fixação, e não critérios de EEE, determinam a invasão. O resultado do jogo falcão-pomba pressupõe $C>V$; se $V>C$, então todos-falcão se torna uma EEE pura, porque lutar é vantajoso. Uma EEE mista não é necessariamente um único indivíduo randomizando; pode ser um polimorfismo estável de indivíduos com estratégias puras. A definição estática de EEE coincide com a estabilidade assintótica na dinâmica do replicador para muitos jogos de duas estratégias, mas não precisa coincidir em jogos com múltiplas estratégias ou pagamentos não lineares. Por fim, a condição de EEE de segunda ordem só é necessária quando os pagamentos de primeira ordem empatam; verificar apenas $a>c$ deixa passar casos em que $a=c$ e $b>d$.

### Erro comum

Os estudantes frequentemente pensam que a frequência mista de falcões na EEE é $C/V$ ou $V/(V+C)$ em vez de $V/C$. Também dizem que uma estratégia é EEE sempre que seu pagamento contra si mesma supera o pagamento do mutante contra o residente, e esquecem a condição de segunda ordem quando esses são iguais. No teste de aptidão de invasão, podem inverter a diferença e escrever $a-c$; um mutante invade quando seu pagamento contra o residente supera o pagamento do residente contra si mesmo, então a aptidão é $c-a$. Por fim, podem supor que estratégias puras são sempre EEE; no jogo falcão-pomba, nenhuma estratégia pura é estável quando $C>V$.

## Conceitos relacionados

Esta aula se baseia na equação do replicador e em estratégias mistas na teoria dos jogos. Ela se conecta a conflito animal, cooperação e teoria dos jogos evolutiva em populações estruturadas.
