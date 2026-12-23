> Conteúdo adaptado de [Algebrica](https://algebrica.org/cosine-similarity/), CC BY-NC 4.0

## O que é similaridade de cossenos

Ao trabalhar com grandes coleções de texto, torna-se necessário dispor de ferramentas que permitam a um computador avaliar quão semelhantes dois documentos são entre si. Uma das abordagens mais amplamente utilizadas nesse contexto é a similaridade de cossenos, uma medida enraizada na álgebra linear que quantifica a relação entre dois vetores em termos do ângulo que eles formam.

A ideia central é que qualquer documento pode ser representado como um [vetor](<../vectors/>) em um espaço de alta dimensão, onde cada componente corresponde a uma característica do texto, como a frequência de uma determinada palavra ou sua relevância contextual. Uma vez que dois documentos tenham sido codificados dessa forma, seu grau de similaridade pode ser avaliado examinando a relação geométrica entre os vetores correspondentes. O que distingue a similaridade de cossenos de medidas de distância mais simples é que ela se concentra inteiramente na orientação dos vetores, desconsiderando sua magnitude: dois documentos serão considerados semelhantes se apontarem aproximadamente na mesma direção no espaço de características, independentemente de seu comprimento.

O nome da medida vem diretamente da [função cosseno](<../cosine-function/>): a similaridade de cossenos é definida como o cosseno do ângulo entre os dois vetores, e seu valor é expresso pela seguinte fórmula, que é discutida em detalhes na próxima seção:

\[C_s(V_x, V_y) = \frac{V_x \cdot V_y}{\|V_x\| \, \|V_y\|} \]

Embora existam métodos mais sofisticados para medir similaridade semântica, como embeddings neurais ou modelos de linguagem baseados em transformers, a similaridade de cossenos oferece um equilíbrio atraente entre simplicidade matemática e eficácia prática. Ela é amplamente utilizada em sistemas de recomendação, classificação automática de textos e busca semântica, onde a capacidade de avaliar rapidamente a relação entre documentos é essencial. A seguir, veremos como calcular a similaridade de cossenos passo a passo, começando por um exemplo concreto envolvendo um pequeno conjunto de frases.

> Vale a pena ter em mente que a similaridade de cossenos não carrega nenhuma compreensão semântica da linguagem. A medida não capta o significado real das palavras ou frases, mas opera puramente com uma noção geométrica de proximidade entre vetores. Dois documentos podem ser julgados semelhantes porque suas representações numéricas apontam na mesma direção, mesmo quando seu conteúdo é conceitualmente não relacionado e, inversamente, documentos com significados intimamente relacionados podem parecer distantes se suas representações vetoriais diferirem em orientação.

## Distância entre vetores e suas limitações

Antes de introduzir a similaridade de cossenos, vale a pena examinar uma abordagem mais elementar para medir quão próximos dois vetores estão, a saber, a distância euclidiana. Dados dois vetores \(\mathbf{u} = (u_1, u_2, \ldots, u_n)\) e \(\mathbf{v} = (v_1, v_2, \ldots, v_n)\), a distância euclidiana entre eles é definida da seguinte forma:

\[d(\mathbf{u}, \mathbf{v}) = \sqrt{\sum_{i=1}^{n} (u_i - v_i)^2} \]

Essa fórmula mede a distância em linha reta entre os dois pontos no espaço \(n\)-dimensional que os vetores identificam.

![](/diagrams/algebrica/euclidean-distance.png)

Um valor pequeno de \(d(\mathbf{u}, \mathbf{v})\) indica que os dois vetores estão geometricamente próximos um do outro, enquanto um valor grande indica que estão distantes. Como a distância euclidiana é uma quantidade ilimitada, às vezes é conveniente convertê-la em uma pontuação de similaridade que assume valores em um intervalo limitado. Uma maneira comum de fazer isso é por meio da seguinte transformação:

\[\text{sim}(\mathbf{u}, \mathbf{v}) = \frac{1}{1 + d(\mathbf{u}, \mathbf{v})} \]

Essa expressão mapeia a distância para um valor no intervalo \((0, 1]\). Quando os dois vetores são idênticos, a distância é zero e a similaridade é igual a 1. À medida que a distância aumenta, a similaridade diminui monotonicamente em direção a 0, sem nunca alcançá-lo.


A distância euclidiana, no entanto, tem uma limitação significativa quando aplicada à análise de textos: ela é sensível à magnitude dos vetores, e não apenas à sua direção. Dois documentos que discutem exatamente os mesmos tópicos produzirão vetores que apontam na mesma direção, mas um deles pode ter uma norma muito maior simplesmente porque é mais longo. A distância euclidiana indicaria então que os dois documentos estão distantes, mesmo que seu conteúdo seja essencialmente idêntico. A similaridade de cossenos resolve essa limitação normalizando os vetores antes de compará-los, de modo que apenas o ângulo entre as duas direções seja levado em conta.

## Como calcular a similaridade de cossenos entre dois vetores

A similaridade de cossenos é definida como o cosseno do ângulo formado por dois vetores em um dado [espaço vetorial](<../vector-spaces/>). Dados dois vetores \(\mathbf{V_x}\) e \(\mathbf{V_y}\) em \(\mathbb{R}^n\), a similaridade de cossenos entre eles é expressa pela seguinte fórmula:

\[C_s(V_x, V_y) = \frac{\displaystyle\sum_{i=1}^{n} V_{x_i} \cdot V_{y_i}}{\sqrt{\displaystyle\sum_{i=1}^{n} (V_{x_i})^2} \cdot \sqrt{\displaystyle\sum_{i=1}^{n} (V_{y_i})^2}} \]

Em notação compacta, usando o produto escalar e a norma euclidiana, a mesma expressão assume a seguinte forma:

\[C_s(V_x, V_y) = \frac{V_x \cdot V_y}{\|V_x\| \, \|V_y\|} \]

Nessas expressões, \(V_x \cdot V_y\) denota o produto escalar dos dois vetores, enquanto \(\|V_x\|\) e \(\|V_y\|\) são suas respectivas normas euclidianas. Dividir pelo produto das normas é precisamente o passo de normalização que remove o efeito da magnitude dos vetores e retém apenas a informação direcional.

![](/diagrams/algebrica/cosine-similarity.png)

O valor da similaridade de cossenos varia entre \(-1\) e 1. Na análise de textos, onde as componentes dos vetores são não negativas por construção, o intervalo fica restrito a \([0, 1]\). Um valor próximo de 1 indica que o ângulo entre os dois vetores é pequeno, ou seja, os vetores são quase paralelos e os documentos correspondentes são altamente semelhantes. Um valor próximo de 0 indica que os vetores são quase ortogonais e, portanto, que os dois documentos compartilham pouco ou nenhum conteúdo em comum.

> Do ponto de vista puramente matemático, um valor de \(-1\) indica que os dois vetores apontam em direções exatamente opostas, formando um ângulo de \(180°\). Esse caso não ocorre na análise de textos, onde todas as componentes dos vetores são não negativas, mas permanece parte da definição matemática geral.

## Exemplo 1

Considere três frases para as quais desejamos determinar o grau de similaridade mútua:

  * \(x\) = Gosto de ler romances de suspense.
  * \(y\) = Prefiro ler romances de suspense.
  * \(z\) = Ontem, cheguei tarde.


Uma inspeção preliminar sugere que as frases \(x\) e \(y\) compartilham um tema comum, enquanto a frase \(z\) é claramente não relacionada às outras duas.

O primeiro passo consiste em transformar cada frase em um vetor, extraindo todas as palavras distintas e registrando sua frequência de ocorrência. Antes de fazer isso, removemos palavras que carregam pouco conteúdo semântico, como a conjunção "de", o pronome "eu" e o verbo "ser". Esse passo de filtragem, conhecido como remoção de stop words, é prática padrão na análise de textos, particularmente ao trabalhar com grandes corpora, pois garante que os vetores resultantes reflitam apenas os elementos lexicais mais significativos.

| cheguei| gosto| ontem| prefiro| ler| romances| suspense| tarde  
---|---|---|---|---|---|---|---|---  
\(V_x\)| 0| 1| 0| 0| 1| 1| 1| 0  
\(V_y\)| 0| 0| 0| 1| 1| 1| 1| 0  
\(V_z\)| 1| 0| 1| 0| 0| 0| 0| 1  
  
O resultado desse processo é a matriz termo-documento anterior, onde cada entrada indica se uma determinada palavra está presente na frase correspondente. Os valores são binários nesse caso porque cada palavra significativa aparece no máximo uma vez em cada frase; em geral, as entradas também podem representar frequências brutas de palavras ou valores ponderados, como pontuações TF-IDF. A representação vetorial das três frases é, portanto, a seguinte:

  * \(V_x = [0, 1, 0, 0, 1, 1, 1, 0]\)
  * \(V_y = [0, 0, 0, 1, 1, 1, 1, 0]\)
  * \(V_z = [1, 0, 1, 0, 0, 0, 0, 1]\)


Aplicamos agora a fórmula da similaridade de cossenos ao par \((V_x, V_y)\), do qual esperamos obter um valor de similaridade alto. A fórmula a ser calculada é a seguinte:

\[C_s(V_x, V_y) = \frac{V_x \cdot V_y}{\|V_x\| \, \|V_y\|} \]

Começamos calculando o produto escalar \(V_x \cdot V_y\). Multiplicando as componentes correspondentes dos dois vetores e somando os resultados, obtemos:

\[V_x \cdot V_y = (0 \cdot 0) + (1 \cdot 0) + (0 \cdot 0) + (0 \cdot 1) + (1 \cdot 1) + (1 \cdot 1) + (1 \cdot 1) + (0 \cdot 0) = 3 \]

Calculamos então a norma euclidiana de cada vetor, que aparece no denominador da fórmula. A norma de \(V_x\) é dada por:

\[\|V_x\| = \sqrt{0^2 + 1^2 + 0^2 + 0^2 + 1^2 + 1^2 + 1^2 + 0^2} = \sqrt{4} = 2 \]

A norma de \(V_y\) é calculada da mesma forma:

\[\|V_y\| = \sqrt{0^2 + 0^2 + 0^2 + 1^2 + 1^2 + 1^2 + 1^2 + 0^2} = \sqrt{4} = 2 \]

Substituindo os valores calculados na fórmula, obtemos uma similaridade de cossenos de:

\[C_s(V_x, V_y) = \frac{3}{2 \times 2} = \frac{3}{4} = 0,75 \]

## O ângulo entre vetores

Para encontrar o ângulo \(\theta\) entre os dois vetores \(V_x\) e \(V_y\) a partir do valor da similaridade de cossenos, aplicamos a função [arco-cosseno](<../arcsine-and-arccosine>). Como a similaridade de cossenos é definida como o cosseno do ângulo entre os dois vetores, o ângulo pode ser recuperado invertendo essa relação. No presente caso, obtemos:

\[\theta = \arccos(0,75) \approx 41,4^\circ \]

Esse resultado é consistente com o alto valor de similaridade calculado anteriormente: um ângulo de aproximadamente \(41,4^\circ\) indica que os dois vetores estão orientados em direções quase iguais no espaço de características. Em geral, à medida que o ângulo entre dois vetores diminui em direção a zero, sua similaridade de cossenos se aproxima de 1, refletindo um grau crescente de similaridade entre os documentos correspondentes.

## Similaridade de cossenos e ortogonalidade de vetores

Calculemos agora a similaridade de cossenos entre \(V_x\) e \(V_z\), que representam frases com assuntos completamente diferentes. O produto escalar \(V_x \cdot V_z\) é obtido multiplicando as componentes correspondentes dos dois vetores e somando os resultados:

\[V_x \cdot V_z = (0 \cdot 1) + (1 \cdot 0) + (0 \cdot 1) + (0 \cdot 0) + (1 \cdot 0) + (1 \cdot 0) + (1 \cdot 0) + (0 \cdot 1) = 0 \]

Como o numerador da fórmula da similaridade de cossenos é igual a zero, a similaridade de cossenos entre \(V_x\) e \(V_z\) também é igual a zero. Esse resultado indica que os dois vetores são ortogonais, ou seja, não compartilham nenhuma característica em comum. Do ponto de vista linguístico, isso é totalmente consistente com a observação de que as frases \(x\) e \(z\) não têm palavras em comum depois que as stop words foram removidas.

## Implementação em Python

Abaixo está um exemplo de código Python para calcular a similaridade de cossenos dos vetores \(V_x\) e \(V_y\). Ele precisa apenas do NumPy, portanto roda em qualquer ambiente Python com `numpy` instalado.
    
    
    import numpy as np
    # Define the vectors
    Vx = np.array([0, 1, 0, 0, 1, 1, 1, 0])
    Vy = np.array([0, 0, 0, 1, 1, 1, 1, 0])
    # Function to calculate cosine similarity
    def cosine_similarity(vector1, vector2):
        # Calculate the dot product
        dot_product = np.dot(vector1, vector2)
        # Calculate the norms of each vector
        norm1 = np.linalg.norm(vector1)
        norm2 = np.linalg.norm(vector2)
        # Calculate the cosine similarity
        cosine_sim = dot_product / (norm1 * norm2)
        return cosine_sim
    # Calculate and print the cosine similarity
    similarity = cosine_similarity(Vx, Vy)
    print(f"Cosine similarity (Vx,Vy): {similarity}")
    

> Tendo removido algumas palavras das frases originais do exemplo para tornar a avaliação mais precisa, as frases foram inseridas diretamente como vetores no código, retornando um valor de similaridade de cossenos de 0,75. Para um exemplo completo que parte das frases brutas, pode-se considerar, em vez disso, o código a seguir. Nesse caso, o valor da similaridade de cossenos entre \(V_x\) e \(V_y\) será aproximadamente 0,48.

    
    
    from sklearn.feature_extraction.text import TfidfVectorizer
    from sklearn.metrics.pairwise import cosine_similarity
    sentences = [
        "I am fond of reading thriller novels.",  # x
        "I prefer reading thriller novels.",      # y
        "Yesterday, I arrived late."              # z
    ]
    # Initialize a TF-IDF Vectorizer
    vectorizer = TfidfVectorizer()
    # Fit and transform the sentences to a TF-IDF matrix
    tfidf_matrix = vectorizer.fit_transform(sentences)
    # Compute the cosine similarity matrix
    cosine_sim = cosine_similarity(tfidf_matrix, tfidf_matrix)
    print("Cosine Similarity Matrix:\n", cosine_sim)
    

## Conclusões

A similaridade de cossenos é uma medida matematicamente bem fundamentada e computacionalmente eficiente para avaliar o grau de similaridade entre documentos de comprimento moderado. Sua principal força está na normalização que realiza: ao focar na direção dos vetores em vez de sua magnitude, ela identifica corretamente como semelhantes aqueles documentos que compartilham o mesmo conteúdo temático, independentemente de seu comprimento.

Para documentos mais longos, no entanto, a situação é mais nuançada. À medida que o comprimento de um texto aumenta, também aumenta a complexidade de sua estrutura semântica, e um único ângulo em um espaço vetorial de frequência de termos pode não ser mais suficiente para capturar diferenças sutis de significado. Nesses casos, abordagens mais sofisticadas, como representações vetoriais densas produzidas por modelos de linguagem neurais, são geralmente mais apropriadas.

Técnica

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

3

Requer

0

Habilita

Os seguintes conceitos, [Função cosseno](https://algebrica.org/cosine-function/), [Espaços vetoriais](https://algebrica.org/vector-spaces/), [Vetores](https://algebrica.org/vectors/), são exigidos como pré-requisitos para este verbete.
