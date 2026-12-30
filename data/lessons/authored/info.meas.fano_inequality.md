# Desigualdade de Fano e cotas de erro

A desigualdade de Fano converte uma cota sobre a probabilidade de erro de decodificação em uma cota superior para a entropia condicional da mensagem dado o sinal de saída do canal. Ela é a ponte entre a entropia da informação e a probabilidade de erro nas provas de recíproca.

## Desigualdade de Fano e probabilidade de erro

Seja $S$ uma variável aleatória sobre um alfabeto finito de tamanho $M$ e seja $\hat S(Y)$ um estimador. Defina a probabilidade de erro $P_e=\Pr(\hat S(Y)\ne S)$. A desigualdade de Fano afirma que
$$H(S\mid Y)\le h_2(P_e)+P_e\log_2(M-1)\le 1+P_e\log_2 M.$$
A demonstração introduz o indicador de erro $E=\mathbf 1\{\hat S(Y)\ne S\}$ e aplica a regra da cadeia a $H(S,E\mid Y)=H(E\mid Y)+H(S\mid E,Y)$. O termo de erro contribui com $h_2(P_e)$, enquanto o termo sem erro é nulo e o termo com erro é limitado por $\log_2(M-1)$.

## Cota de recíproca sobre o erro de decodificação

Reorganizando a desigualdade de Fano para $M\ge 3$, obtém-se uma cota inferior para a probabilidade de erro
$$P_e\ge\frac{H(S\mid Y)-1}{\log_2(M-1)}.$$
Para $M=2$ o denominador se anula e usa-se a forma binária exata $H(S\mid Y)\le h_2(P_e)$. Na codificação de canal, $S$ é a mensagem uniformemente distribuída de entropia $\log_2 M$ e $Y$ é o bloco recebido, de modo que a desigualdade de Fano relaciona a incerteza residual à taxa de erro de bloco e fundamenta a cota de recíproca da taxa.

## Caso binário e exatidão

Para uma mensagem binária, a cota se reduz a $H(S\mid Y)\le h_2(P_e)$, que pode ser exata quando o canal é simétrico e as decisões são aleatorizadas de forma ótima. Em $P_e=1/4$ a cota é $h_2(1/4)=0,811278$ bits, e em $P_e=1/8$ ela é $h_2(1/8)=0,543564$ bits. O termo logarítmico $P_e\log_2(M-1)$ responde pelas $M-1$ mensagens candidatas restantes em caso de erro e cresce com o tamanho do alfabeto.

## Dedução

Seja $E=\mathbf 1\{\hat S(Y)\ne S\}$. O condicionamento reduz a entropia, logo
$$H(S\mid Y)\le H(S,E\mid Y)=H(E\mid Y)+H(S\mid E,Y).$$
O indicador binário de erro satisfaz $H(E\mid Y)\le h_2(P_e)$. Quando $E=1$, $S$ assume no máximo $M-1$ valores dados $Y$, de modo que $H(S\mid E=1,Y)\le\log_2(M-1)$; quando $E=0$, essa entropia é nula. Ponderando por $P_e$, obtém-se
$$H(S\mid Y)\le h_2(P_e)+P_e\log_2(M-1)\le 1+P_e\log_2 M.$$

## Exemplo resolvido

Considere uma mensagem de quatro valores e um estimador com probabilidade de erro $P_e=1/8$. Então o termo de entropia binária é
$$h_2(1/8)=-\tfrac18\log_2\tfrac18-\tfrac78\log_2\tfrac78=0,543564\text{ bits}.$$
O ramo de erro também paga $P_e\log_2(M-1)=(1/8)\log_2 3=0,198119$ bits, de modo que a cota de Fano é $0,543564+0,198119=0,741683$ bits. Para a direção da recíproca, suponha $H(S\mid Y)=2$ bits e $M=4$. Então $P_e\ge(2-1)/\log_2 3=0,630930$, de modo que uma taxa de erro abaixo de cerca de 0,631 é impossível com essa entropia residual.

## Contraexemplo

A desigualdade de Fano é uma cota superior para a entropia dada a probabilidade de erro e pode ser frouxa. Para um estimador determinístico com $P_e=0$, ela fornece $H(S\mid Y)\le 0$, o que é exato. Para $M=2$ e $P_e=0,5$, ela fornece $H(S\mid Y)\le 1$ bit, o que é simplesmente a cota trivial da entropia binária e não implica que toda distribuição com entropia abaixo de um seja atingível por um estimador com 50 por cento de erro. Por outro lado, a fórmula ingênua de divisão $(H-1)/\log_2(M-1)$ é indefinida em $M=2$ porque $\log_2 1=0$.

### Erro comum

Um erro comum é aplicar a fórmula da cota inferior para $M\ge 3$ com $M=2$ e dividir por zero, ou usar $H(S)$ em vez de $H(S\mid Y)$ na recíproca. Outro erro é esquecer que $P_e$ na cota é a probabilidade de erro do estimador dado $Y$ e não a probabilidade a priori da mensagem mais provável.

## Conceitos relacionados

Esta aula se apoia em condicionamento, informação mútua e na desigualdade de processamento de dados e conduz à recíproca da codificação de canal e à separação fonte-canal.
