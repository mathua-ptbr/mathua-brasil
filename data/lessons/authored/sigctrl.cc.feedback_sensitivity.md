# Realimentação em malha fechada, sensibilidade e rejeição de distúrbios

A realimentação negativa compara uma saída medida com uma referência e usa o erro para acionar uma planta. Ela reduz a sensibilidade a variações da planta, rejeita distúrbios e molda a largura de banda, mas também introduz restrições de estabilidade. A função de transferência em malha fechada, a função sensibilidade e a função de transferência de distúrbio são os objetos algébricos básicos da análise de realimentação.

## Definição

Considere um laço de realimentação linear e invariante no tempo com função de transferência direta $G(s)$ e função de transferência de realimentação $H(s)$ no caminho que retorna a saída a um somador negativo. A função de transferência em malha fechada é $T(s)=G(s)/(1+G(s)H(s))$ e a função sensibilidade é $S(s)=1/(1+G(s)H(s))$. Vale a identidade $S+HT=1$. Para realimentação unitária $H=1$, isso se torna $S+T=1$. Se um distúrbio $D(s)$ entra na entrada da planta, sua contribuição para a saída é $G(s)D(s)/(1+G(s)H(s))$. Todas as fórmulas exigem que $1+GH$ não seja identicamente nulo na frequência de operação e assumem que o laço é internamente estável.

## Ganho em malha fechada a partir dos caminhos direto e de realimentação

O laço de realimentação negativa reduz o papel do ganho direto na resposta em malha fechada. Em corrente contínua, com ganho direto $G$ e realimentação $H$, o ganho em malha fechada é $T=G/(1+GH)$. Quando $GH$ é muito maior que um, $T$ se aproxima de $1/H$, de modo que o ganho em malha fechada é determinado principalmente pela rede de realimentação, desde que o laço permaneça estável. Aumentar $G$ com $H$ positivo fixo aumenta $T$ em direção ao limite $1/H$ por baixo.

## Sensibilidade e rejeição de distúrbios

A sensibilidade $S=1/(1+GH)$ mede quão fortemente o comportamento em malha fechada depende de variações multiplicativas da planta e captura a rejeição de distúrbios em baixa frequência. Para um distúrbio $D$ que entra na entrada da planta, a contribuição na saída é $PD/(1+PC)$, em que $P$ é a planta e $C$ o controlador. Um ganho de laço $PC$ grande torna essa função de transferência de distúrbio pequena. Ao mesmo tempo, a função de transferência de referência $PC/(1+PC)$ se aproxima de um, de modo que a saída segue o comando.

## Compromisso do colchão d'água e robustez

A realimentação não pode tornar a sensibilidade pequena em todas as frequências respeitando causalidade e estabilidade. A integral de sensibilidade de Bode restringe o quanto a sensibilidade pode ser empurrada para baixo de um quando a sensibilidade complementar excede um em outras frequências. Ganho de laço alto em frequências em que a planta tem atraso de fase pode desestabilizar o laço em vez de rejeitar distúrbios. Os projetistas moldam o cruzamento do laço de modo que $|T|$ decaia antes que a fase atinja $-180^\circ$ e usam margens de fase e de ganho para medir a robustez.

## Dedução

No somador, o erro é $E=R-HY$ e a equação da planta é $Y=GE$. Substitua $E=R-HY$ em $Y=GE$ para obter $Y=G(R-HY)$, logo $Y(1+GH)=GR$ e $T=Y/R=G/(1+GH)$. A função de transferência do erro é $E/R=1/(1+GH)=S$, e $R-Y=(1-T)R=HTR$ fornece a relação complementar. Para um distúrbio $D$ somado à entrada da planta, $Y=G(D+E)=G(D+R-HY)$; fazendo $R=0$, obtém-se $Y=GD/(1+GH)$.

## Exemplo resolvido

Para $G=20$ e $H=3$, o ganho em malha fechada em corrente contínua é $T=20/(1+60)=20/61\approx0.33$. Com $G=5$ e $H=1$, a sensibilidade é $S=1/(1+5)=1/6\approx0.17$, de modo que cerca de dezessete por cento de uma variação de ganho da planta em baixa frequência passa para a resposta relativa em malha fechada quando a sensibilidade complementar está próxima de um. Para planta $P=8$ e controlador $C=5$ com distúrbio $D=3$ na entrada da planta, a contribuição em regime permanente na saída é $P D/(1+PC)=24/(1+40)=24/41\approx0.59$.

## Contraexemplo

A melhoria por realimentação não é incondicional em relação ao sinal. Se o caminho de realimentação tem sinal negativo tal que $H=-0.5$ com ganho direto $G=2$, então $GH=-1$ e o denominador $1+GH$ se anula. O ganho algébrico em malha fechada $G/(1+GH)$ é indefinido e o laço tem um polo na fronteira de estabilidade, de modo que aumentar o ganho perto de tal condição não pode reduzir a sensibilidade; ele leva o laço em direção à instabilidade.

### Erro comum

Um erro comum é confundir a sensibilidade $S$ com o ganho em malha fechada $T$ e escrever $S+T=1$ quando a realimentação $H$ não é unitária; a identidade geral correta é $S+HT=1$. Outro erro é esquecer o sinal da realimentação negativa no denominador e usar $1-GH$ por engano, o que inverte as conclusões de estabilidade e pode prever ganho onde o laço real não tem nenhum.

## Conceitos relacionados

Esta aula se baseia em Interconexões LTI em série, paralelo e realimentação e em Transformada de Laplace bilateral e regiões de convergência. Ela prepara Tipo de sistema e erros de rastreamento em regime permanente, Critério algébrico de estabilidade de Routh-Hurwitz e Margem de ganho, margem de fase e robustez.
