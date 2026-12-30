# Número básico de reprodução e limiar epidêmico

O número básico de reprodução $R_0$ é o número esperado de infecções secundárias produzidas por um indivíduo infeccioso típico em uma população completamente suscetível. Para o modelo SIR, ele é igual à taxa de transmissão dividida pela taxa de recuperação. $R_0$ determina se uma epidemia cresce ou se extingue e estabelece a fração crítica de suscetíveis abaixo da qual a transmissão não consegue se sustentar.

## Hipóteses do modelo

Para o modelo SIR com coeficiente de transmissão $\beta>0$ e taxa de recuperação $\gamma>0$ em uma população de tamanho constante $N$, defina $R_0=\beta/\gamma$. Na fase inicial, quase todos são suscetíveis, de modo que $S/N\approx 1$ e a equação dos infectados se lineariza como $dI/dt\approx (\beta-\gamma)I$. A fração limiar é $s_c=1/R_0=\gamma/\beta$ para a proporção de suscetíveis. O mesmo limiar se aplica a qualquer doença com uma única classe infecciosa e período infeccioso com distribuição exponencial.

## Dedução

### Número básico de reprodução R0

Em um modelo SIR, um indivíduo infeccioso faz $\beta$ contatos efetivos por unidade de tempo quando a população está totalmente suscetível. O período infeccioso tem média $1/\gamma$, pois a recuperação ocorre à taxa per capita $\gamma$. Multiplicando, obtém-se $R_0=\beta\cdot(1/\gamma)=\beta/\gamma$. Se $R_0>1$, um caso gera mais de um novo caso e um surto cresce; se $R_0<1$, a transmissão se extingue; se $R_0=1$, a doença está no limiar. A definição pressupõe uma população totalmente suscetível, de modo que o número efetivo de reprodução no instante $t$ é $R_t=R_0 S(t)/N$, e não a constante $R_0$.

## Taxa de crescimento exponencial inicial

Próximo do estado livre de doença, $S/N\approx 1$ e $dI/dt=(\beta-\gamma)I$, cuja solução é $I(t)=I(0)e^{rt}$ com $r=\beta-\gamma$. Como $R_0=\beta/\gamma$, a taxa de crescimento é $r=\gamma(R_0-1)$. Se $R_0>1$, então $r>0$ e os casos aumentam exponencialmente; se $R_0<1$, então $r<0$ e os casos diminuem. O tempo de duplicação durante o crescimento inicial é $t_d=\ln 2/r$ quando $r>0$. Medir $r$ e conhecer $\gamma$ permite estimar $R_0=1+r/\gamma$ mesmo quando as taxas absolutas de contato são difíceis de medir.

## Fração crítica de suscetíveis

Em uma dada fração de suscetíveis $s=S/N$, a taxa de crescimento per capita dos indivíduos infectados é $\beta s-\gamma=\gamma(R_0s-1)$. Ela é positiva quando $s>1/R_0$ e negativa quando $s<1/R_0$. Assim, $s_c=1/R_0=\gamma/\beta$ é a fração crítica de suscetíveis: uma epidemia cresce enquanto a proporção de suscetíveis excede $s_c$ e começa a diminuir quando o esgotamento a empurra abaixo de $s_c$. Equivalentemente, a fração crítica de imunes é $1-s_c=1-1/R_0$, que é o limiar de imunidade coletiva. Para uma doença com $R_0=3$, a fração crítica de suscetíveis é $1/3$ e o limiar de imunidade coletiva é $2/3$.

## Exemplo resolvido

Suponha $\beta=0,5$ por dia e $\gamma=0,1$ por dia. Então $R_0=0,5/0,1=5$, que é maior que um, de modo que um surto cresce. A taxa de crescimento inicial é $r=0,5-0,1=0,4$ por dia e o tempo de duplicação é $\ln 2/0,4\approx 1,73$ dias. A fração crítica de suscetíveis é $s_c=1/5=0,2$, de modo que, quando menos de 20 por cento da população é suscetível, a curva de infectados diminui. O limiar de imunidade coletiva correspondente é $1-0,2=0,8$, ou 80 por cento de imunes.

## Contraexemplo e limitações

$R_0$ não é uma constante biológica fixa de um patógeno; ele depende dos padrões de contato, da densidade populacional e do comportamento. Para uma doença com múltiplos estágios ou vetores, a razão simples $\beta/\gamma$ falha e é preciso calcular uma matriz de próxima geração, como em modelos SEIR ou transmitidos por vetores. Além disso, $R_0$ descreve a transmissão em uma população totalmente suscetível; usá-lo diretamente após a vacinação superestima o número efetivo de reprodução. Por fim, $R_0=1$ é um limiar nítido apenas no modelo determinístico; próximo de um, a extinção estocástica pode ocorrer mesmo quando $R_0>1$ para um surto pequeno.

### Erro comum

Os estudantes frequentemente tratam $R_0$ como uma porcentagem, escrevendo $R_0=300$ por cento e depois usando 300 em fórmulas que esperam 3. As porcentagens devem ser convertidas em decimais ou razões adimensionais. Outro erro é definir $R_0=\beta-\gamma$; essa diferença é a taxa de crescimento, não o número de reprodução. Por fim, podem confundir a fração crítica de suscetíveis $1/R_0$ com a fração de imunes $1-1/R_0$.

## Conceitos relacionados

Esta aula se baseia no modelo SIR. Ela leva à relação de tamanho final, à imunidade coletiva, à latência do SEIR e à matriz de próxima geração.
