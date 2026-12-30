# Equilíbrios de sinalização separadores, agregadores e híbridos

Jogos de sinalização frequentemente têm múltiplos tipos de equilíbrio, distinguidos por quanta informação o sinal revela. Um equilíbrio separador usa sinais diferentes para cada tipo, um equilíbrio agregador usa um único sinal para todos os tipos e um equilíbrio híbrido usa mistura por pelo menos um tipo. Qual equilíbrio existe depende da priori, da estrutura de custos e das respostas do receptor a sinais fora do caminho de equilíbrio.

## Payoffs e incentivos no equilíbrio separador

Em um equilíbrio separador, o tipo alto escolhe um nível de educação que sinaliza seu tipo, recebendo salário $w_H$ e pagando custo $c_H e$, enquanto o tipo baixo não escolhe sinal custoso e recebe $w_L$. A vantagem líquida da separação sobre a agregação para o tipo alto é
$$(w_H-c_H e)-w_L.$$
Por exemplo, com $w_H=420$, $w_L=180$, $c_H=12$ e $e=15$, a vantagem líquida é $420-180-180=60$. A separação também exige que o tipo baixo não imite o sinal do tipo alto, de modo que o custo $c_L e$ do tipo baixo deve ser pelo menos $w_H-w_L$.

## Equilíbrio agregador e o salário de agregação

Em um equilíbrio agregador, ambos os tipos escolhem o mesmo sinal e o receptor paga a produtividade esperada com base na priori. Se o tipo alto tem probabilidade a priori $p$ por cento e as produtividades são $w_H$ e $w_L$, o salário de agregação é
$$w_{\text{pool}}=\frac{p}{100}w_H+\left(1-\frac{p}{100}\right)w_L.$$
Por exemplo, com $p=40$, $w_H=250$ e $w_L=150$, o salário de agregação é $0,4(250)+0,6(150)=190$. A agregação se sustenta se nenhum tipo preferir desviar para outro sinal dadas as crenças do receptor fora do caminho de equilíbrio.

## Limiar de educação compatível com incentivos

Com prioris iguais para os tipos alto e baixo, o salário de agregação é $(w_H+w_L)/2$. Para que o tipo baixo não imite a educação separadora $e$ do tipo alto, seu payoff de imitação $w_H-c_L e$ deve ser no máximo o payoff de agregação, logo
$$e\ge\frac{w_H-w_{\text{pool}}}{c_L}=\frac{w_H-w_L}{2c_L}.$$
Por exemplo, com $w_H=300$, $w_L=100$ e $c_L=20$, o salário de agregação é 200, e a educação separadora mínima é $(300-200)/20=5$ unidades. Em $e=5$ o tipo baixo é exatamente indiferente, e qualquer educação maior desencoraja estritamente a imitação.

## Definição

Em um jogo de sinalização com dois tipos $\{H,L\}$, um equilíbrio de Bayes-Nash ou bayesiano perfeito é separador se os tipos alto e baixo escolhem sinais diferentes, agregador se escolhem o mesmo sinal e híbrido se pelo menos um tipo mistura e os sinais revelam parcialmente o tipo. Um equilíbrio separador deve satisfazer a compatibilidade de incentivos para ambos os tipos dadas crenças do receptor iguais ao tipo verdadeiro em cada sinal, enquanto um equilíbrio agregador exige crenças do receptor iguais à priori no sinal comum e crenças adequadas fora do caminho de equilíbrio.

## Dedução

Os incentivos de separação comparam o payoff do sinal atribuído com o payoff de imitar o outro tipo. Com custos de educação lineares, a separação do tipo alto dá $w_H-c_H e$ e a agregação do tipo baixo dá $w_L$. O tipo alto prefere separar quando $w_H-c_H e\ge w_L$, e o tipo baixo não imita quando $w_H-c_L e\le w_L$. A agregação dá a ambos os tipos o salário esperado a posteriori $w_{\text{pool}}=p w_H+(1-p)w_L$ quando nenhuma informação é revelada. Para prioris iguais e um tipo baixo que receberia $w_L$ sem sinal, desencorajar a imitação exige $w_H-c_L e\le (w_H+w_L)/2$, o que se rearranja para $e\ge(w_H-w_L)/(2c_L)$.

## Exemplo resolvido

Suponha que os tipos alto e baixo sejam igualmente prováveis e produzam 280 e 120. O custo de educação do tipo baixo é $c_L=16$ por unidade. O salário de agregação é $(280+120)/2=200$. Para impedir que o tipo baixo imite uma educação separadora $e$, a condição é $280-16e\le200$, logo $16e\ge80$ e $e\ge5$. Se o tipo alto tem custo $c_H=8$ por unidade, seu payoff de separação em $e=5$ é $280-40=240$, que excede o salário de agregação 200, então ambas as restrições de incentivo se verificam e a separação é possível.

## Contraexemplo

A agregação nem sempre pode ser sustentada apenas escolhendo crenças fora do caminho de equilíbrio. Se o tipo alto pode desviar para um sinal diferente que revela seu tipo e produz um payoff acima do salário de agregação mesmo após pagar o custo de educação, e se a crença do receptor após esse desvio deve atribuir probabilidade um ao tipo alto pelo critério intuitivo, então a agregação se desfaz. As crenças fora do caminho de equilíbrio devem ser consistentes com a racionalidade sequencial, e refinamentos podem eliminar equilíbrios agregadores.

### Erro comum

Os estudantes frequentemente ignoram a restrição de incentivo do tipo baixo ao verificar a separação, ou calculam o salário de agregação usando pesos iguais mesmo quando a priori é desigual. Ambos os tipos devem satisfazer suas respectivas desigualdades, e a probabilidade a priori deve ser usada explicitamente no salário de agregação.

## Conceitos relacionados

Esta aula se baseia no equilíbrio bayesiano perfeito e na atualização de crenças.
