# Valores prospectivos de apólice e reservas de prêmio puro

Uma reserva de apólice é o montante que a seguradora deve manter para honrar obrigações futuras de apólices já em vigor. O método prospectivo avalia os benefícios futuros menos os prêmios futuros na data de avaliação, usando as premissas correntes de mortalidade e juros. É a medida estatutária e contábil padrão para reservas de prêmio puro e conecta-se diretamente à variável aleatória de perda na emissão.

## Reserva prospectiva de prêmio puro com prêmio dado

A reserva prospectiva de prêmio puro na duração $t$ para uma apólice de vida inteira é ${}_tV=B A_{x+t}-P\ddot a_{x+t}$, em que $B$ é o capital segurado, $A_{x+t}$ é o valor futuro do seguro de vida inteira para a idade atingida $x+t$ e $\ddot a_{x+t}$ é a anuidade antecipada futura, e $P$ é o prêmio puro anual fixado na emissão. Com $B=100{,}000$, $A$ futuro $=0.40$, $\ddot a$ futuro $=10$ e $P=3{,}500$, a reserva é $40{,}000-35{,}000=5{,}000$. Se os ativos excedem esse passivo, a seguradora tem superávit; se os ativos ficam aquém, a reserva revela uma deficiência. A reserva cresce geralmente com a duração, à medida que os prêmios futuros se tornam menos numerosos em relação aos benefícios remanescentes.

## Reserva prospectiva para seguro temporário

Para o seguro temporário, a reserva prospectiva usa os fatores do prazo remanescente: ${}_tV^1=B A^1_{x+t:\overline{n-t}|}-P\ddot a_{x+t:\overline{n-t}|}$. Se na duração $t$ o valor do seguro temporário remanescente é 0,10 por unidade sobre $B=50{,}000$, a anuidade antecipada remanescente é 7 e o prêmio anual é $P=500$, então a reserva é $50{,}000(0.10)-500(7)=5{,}000-3{,}500=1{,}500$. Observe que tanto o fator de mortalidade quanto o fator de anuidade referem-se ao prazo remanescente $n-t$, não ao prazo original $n$; usar os fatores originais mistura cobertura passada e futura.

## Reserva prospectiva a partir da equivalência na emissão

A reserva prospectiva pode ser calculada a partir da equivalência na emissão sem um prêmio fornecido separadamente. Se na emissão $B=100{,}000$, $A_0=0.30$ e $\ddot a_0=12$, então $P=100{,}000(0.30)/12=2{,}500$. Na duração $t$ com $A_t$ futuro $=0.35$ e $\ddot a_t=9$, a reserva é ${}_tV=100{,}000(0.35)-2{,}500(9)=35{,}000-22{,}500=12{,}500$. Esse cálculo mostra explicitamente que a reserva é a obrigação futura após subtrair o valor presente esperado do fluxo de prêmios fixo. Alterar as premissas de avaliação altera tanto $A_t$ quanto $\ddot a_t$, enquanto o prêmio contratual $P$ permanece fixo, produzindo uma reserva diferente.

## Definição e notação

Na duração $t$ da apólice, a reserva prospectiva de prêmio puro é ${}_tV=\mathrm{E}[\text{VP dos benefícios futuros}-\text{VP dos prêmios puros futuros}\mid T_x>t]$ avaliada com as premissas de mortalidade e juros de avaliação. Para vida inteira com prêmio nivelado $P$ e capital segurado $B$, ${}_tV=B A_{x+t}-P\ddot a_{x+t}$. Para seguro temporário, a reserva é ${}_tV^1=B A^1_{x+t:\overline{n-t}|}-P\ddot a_{x+t:\overline{n-t}|}$. A reserva é definida condicionalmente à sobrevivência até $t$ e requer fatores futuros bem definidos de seguro e anuidade na idade atingida $x+t$.

## Premissas e escopo

- A mortalidade e os juros de avaliação são especificados na duração $t$ e podem diferir das premissas de precificação, enquanto o prêmio contratual $P$ é fixado na emissão.
- Os prêmios e benefícios seguem o contrato da apólice, com prêmios futuros pagos no início de cada ano enquanto a apólice permanecer em vigor.
- A reserva é uma esperança condicional prospectiva dada a sobrevivência até a duração $t$, de modo que a experiência passada não afeta a fórmula, exceto pelo prêmio fixo.
- Para o seguro temporário, os períodos remanescentes de benefício e prêmio encolhem para $n-t$, e as reservas exigem $t\le n$.

## Dedução

Condicione à sobrevivência até o tempo $t$. Nessa data, o valor presente dos benefícios futuros para uma apólice de vida inteira é $B Z_t$, em que $Z_t=v^{K_{x+t}+1}$ para o tempo de vida remanescente, e o valor presente dos prêmios puros futuros é $P\sum_{j=0}^{K_{x+t}}v^j=P\ddot a_{\overline{K_{x+t}+1}|}$. Tomando as esperanças condicionais, obtém-se ${}_tV=B\mathrm{E}[Z_t]-P\mathrm{E}[\ddot a_{\overline{K_{x+t}+1}|}]=B A_{x+t}-P\ddot a_{x+t}$. Para o seguro temporário, restrinja tanto o indicador de benefício quanto a soma de prêmios ao prazo remanescente $n-t$, obtendo os fatores temporários. Se $P$ não for dado, deduza-o da equivalência na emissão $P=B A_{x}/\ddot a_{x}$ e substitua na fórmula prospectiva.

## Exemplo resolvido

Considere uma apólice de vida inteira com $B=100{,}000$, fatores na emissão $A_0=0.30$ e $\ddot a_0=12$, de modo que o prêmio puro é $P=100{,}000(0.30)/12=2{,}500$. Na duração $t=10$, suponha que os fatores futuros sejam $A_{10}=0.35$ e $\ddot a_{10}=9$. A reserva prospectiva é ${}_{10}V=100{,}000(0.35)-2{,}500(9)=35{,}000-22{,}500=12{,}500$. Para uma apólice temporária com valor de seguro remanescente 0,10 por unidade, anuidade antecipada remanescente 7, capital $50{,}000$ e prêmio $P=500$, a reserva é $50{,}000(0.10)-500(7)=1{,}500$. Como verificação, se a anuidade antecipada futura fosse zero, a reserva seria igual ao valor total do benefício futuro.

## Contraexemplo

Usar fatores da idade de emissão na duração $t$ em vez de fatores da idade atingida superestima ou subestima a reserva. Para o exemplo de vida inteira, usar $A_0=0.30$ e $\ddot a_0=12$ na duração 10 dá $30{,}000-2{,}500(12)=0$, enquanto a reserva correta pela idade atingida é $12{,}500$; os fatores de emissão descrevem uma apólice recém-emitida, não uma já em vigor. Outra falha é inserir um prêmio comercial $G$ na reserva prospectiva de prêmio puro enquanto também se usam valores líquidos de benefício; a reserva resultante mistura premissas de financiamento incompatíveis e não é nem uma reserva de prêmio puro nem um valor de apólice de prêmio comercial.

## Erro comum

Um erro comum é calcular a reserva como prêmios passados menos sinistros passados, que é o método retrospectivo e só é igual à reserva prospectiva sob premissas específicas de equivalência. Outro erro é aplicar o fator $\ddot a_{x+t}$ com a idade original $x$ em vez da idade atingida $x+t$; o segurado envelheceu e a anuidade futura começa na data de avaliação corrente. Por fim, no seguro temporário, os estudantes às vezes esquecem de encurtar o prazo para $n-t$, deixando uma reserva que inclui cobertura além do vencimento do contrato.

## Conceitos relacionados

Esta aula baseia-se em Variável aleatória de perda na emissão. Ela fornece a base para Reservas retrospectivas e igualdade de equivalência e Relações recursivas de reservas e montante líquido em risco.
