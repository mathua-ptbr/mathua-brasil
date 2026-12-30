# Taxa de entropia de processos estocásticos estacionários

A taxa de entropia mede a incerteza média por símbolo em uma longa sequência estacionária. Para fontes iid ela é a entropia de um único símbolo, enquanto para fontes de Markov é a média ponderada pela distribuição estacionária das entropias condicionais das linhas.

## Taxa de entropia de um processo estacionário

Para um processo estocástico discreto no tempo estacionário $\{X_n\}$ a taxa de entropia é
$$H(\mathcal X)=\lim_{n\to\infty}\frac1n H(X_1,\dots,X_n),$$
e pela subaditividade o limite existe e é igual a $\lim_{n\to\infty}H(X_n\mid X^{n-1})$. A estacionariedade faz com que a entropia condicional seja não crescente em $n$, pois condicionar a mais variáveis passadas não pode aumentar a entropia. Para um processo com espaço de estados finito a taxa está entre 0 e $\log_2|\mathcal X|$ bits por símbolo.

## Taxa de entropia de fontes iid e de Markov

Se os símbolos são iid com distribuição $p$, então $H(\mathcal X)=H(X_1)$ e, para um alfabeto uniforme de tamanho $K$, a taxa é $\log_2 K$. Para uma cadeia de Markov estacionária de primeira ordem com matriz de transição $P$ e distribuição estacionária $\pi$, a regra da cadeia e a estacionariedade fornecem
$$H(\mathcal X)=\sum_i \pi_i H(P_{i\cdot}),$$
em que $H(P_{i\cdot})$ é a entropia da linha $i$. Para uma cadeia de dois estados com probabilidades de transição $a=P(1\mid 0)$ e $b=P(0\mid 1)$, a estacionariedade fornece $\pi_0=b/(a+b)$ e $\pi_1=a/(a+b)$.

## Entropia de bloco e o limite da regra da cadeia

Para qualquer bloco finito a regra da cadeia afirma que $H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1})$. Se cada termo condicional após o primeiro é igual a $r$ bits e $H(X_1)=h_1$, isso fornece $H(X_1,\dots,X_n)=h_1+(n-1)r$. Dividindo por $n$ e tomando o limite, recupera-se $H(\mathcal X)=r$. Para uma cadeia de Markov estacionária, a entropia condicional de cada novo símbolo dado seu antecessor imediato já é $r$, de modo que a notação deve distinguir a entropia de um único símbolo $H(X_1)$ da taxa.

## Dedução

Pela regra da cadeia, $H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1})$. Para um processo estacionário os termos $H(X_n\mid X^{n-1})$ são não crescentes em $n$, pois condicionar a mais variáveis passadas não pode aumentar a entropia. Sua média de Cesàro, portanto, converge para $\lim_{n\to\infty}H(X_n\mid X^{n-1})$, o que prova tanto a existência da taxa de entropia quanto sua igualdade com o limite da entropia de bloco. Para símbolos iid todo termo é $H(X_1)$; para uma cadeia de Markov estacionária é $H(X_2\mid X_1)=\sum_i\pi_i H(P_{i\cdot})$.

## Exemplo resolvido

Considere uma cadeia de Markov binária estacionária com $P(1\mid 0)=1/4$ e $P(0\mid 1)=1/2$. As probabilidades estacionárias satisfazem $\pi_0=2\pi_1$ juntamente com $\pi_0+\pi_1=1$, fornecendo $\pi_0=2/3$ e $\pi_1=1/3$. As entropias das linhas são $h_2(1/4)=0,811278$ e $h_2(1/2)=1$. A taxa de entropia é, portanto,
$$H(\mathcal X)=\tfrac23(0,811278)+\tfrac13(1)=0,540852+0,333333=0,874185\text{ bits por símbolo}.$$
Uma média uniforme das duas linhas daria 0,905639 bits e estaria errada, pois a cadeia passa o dobro do tempo no estado 0.

## Contraexemplo

A taxa de entropia não é igual à entropia de um único símbolo. Uma cadeia determinística de dois estados que sempre alterna, de modo que $a=b=1$, tem marginais estacionárias uniformes com $H(X_1)=1$ bit, mas entropia condicional $h_2(1)=0$, logo taxa de entropia 0. Por outro lado, uma fonte iid sobre os mesmos estados tem taxa 1 bit. Reportar $H(X_1)$ no lugar da taxa superestima a informação por símbolo.

### Erro comum

Um erro comum é calcular a média das entropias das linhas de Markov com pesos iguais em vez de usar a distribuição estacionária. Outro erro é supor que a taxa de entropia é igual a $H(X_n\mid X_{n-1})$ para todo $n$ finito quando a ordem de dependência é maior que um. Para cadeias estacionárias de primeira ordem a igualdade vale, enquanto para fontes de ordem superior o condicionamento deve incluir símbolos passados suficientes.

## Conceitos relacionados

Esta aula se apoia em regras da cadeia e processos estacionários e conduz à propriedade de equipartição assintótica, aos conjuntos típicos e à codificação de fonte para fontes de Markov.
